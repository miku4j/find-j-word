package tui

import (
	"fmt"
	"os/exec"
	"strings"
	"sync"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	lip "charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	glam "charm.land/glamour/v2"
	"charm.land/lipgloss/v2"

	"github.com/miku4j/find-j-word/config"
	"github.com/miku4j/find-j-word/internal/scraper"
	"github.com/miku4j/find-j-word/pkg/models"
)

type state int

const (
	stateLoading state = iota
	stateBrowse
	stateDetail
)

type searchResultMsg struct {
	result *models.SearchResult
	err    error
}

type JobItem struct {
	Job *models.Job
}

func (i JobItem) Title() string       { return i.Job.Title }
func (i JobItem) Description() string { return fmt.Sprintf("%s · %s", i.Job.CompanyName, i.Job.SalaryRange()) }
func (i JobItem) FilterValue() string { return i.Job.Title + " " + i.Job.CompanyName }

type model struct {
	state state
	cfg   *config.Config
	err   error

	keyword string
	page    int

	list     lip.Model
	items    []lip.Item
	hasMore  bool
	searchIn bool
	input    textinput.Model

	detailJob *models.Job
	viewport  viewport.Model

	spinner  spinner.Model
	help     help.Model
	loading  bool
	showHelp bool

	width  int
	height int
}

var glamRenderer = sync.OnceValue(func() *glam.TermRenderer {
	r, err := glam.NewTermRenderer(glam.WithWordWrap(80))
	if err != nil {
		return nil
	}
	return r
})

func Run(cfg *config.Config) error {
	m := initialModel(cfg)
	p := tea.NewProgram(m)
	_, err := p.Run()
	return err
}

func initialModel(cfg *config.Config) model {
	items := []lip.Item{}

	delegate := lip.NewDefaultDelegate()
	delegate.ShowDescription = true
	delegate.SetSpacing(0)
	delegate.Styles.SelectedTitle = selectedTitle
	delegate.Styles.SelectedDesc = selectedDesc
	delegate.Styles.NormalTitle = normalTitle
	delegate.Styles.NormalDesc = normalDesc

	l := lip.New(items, delegate, 0, 0)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetShowPagination(false)
	l.SetShowHelp(false)
	l.DisableQuitKeybindings()

	inp := textinput.New()
	inp.Placeholder = "Search jobs..."
	inp.CharLimit = 100
	inp.SetWidth(40)

	vp := viewport.New()
	vp.KeyMap = viewport.DefaultKeyMap()

	s := spinner.New()
	s.Style = lipgloss.NewStyle().Foreground(colPrimary)

	h := help.New()
	h.ShowAll = false

	return model{
		state:    stateLoading,
		cfg:      cfg,
		page:     1,
		list:     l,
		input:    inp,
		viewport: vp,
		spinner:  s,
		help:     h,
		loading:  true,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.loadJobs())
}

func (m *model) loadJobs() tea.Cmd {
	s := scraper.NewGlints(m.cfg)
	return func() tea.Msg {
		r, err := s.Search(m.keyword, m.page)
		return searchResultMsg{result: r, err: err}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		setWidths(msg.Width)
		m.list.SetSize(leftWidth-2, msg.Height-5)
		m.viewport.SetWidth(rightWidth)
		m.viewport.SetHeight(msg.Height - 4)
		m.input.SetWidth(msg.Width - 20)
		m.help.SetWidth(msg.Width)

	case searchResultMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.err = nil
		m.hasMore = msg.result.HasMore
		m.items = make([]lip.Item, len(msg.result.Jobs))
		for i, j := range msg.result.Jobs {
			m.items[i] = JobItem{Job: j}
		}
		m.list.SetItems(m.items)
		m.list.Select(0)
		m.updateDetail()
		m.state = stateBrowse

	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil

	case tea.KeyPressMsg:
		if m.state == stateLoading {
			return m, nil
		}
		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, keys.Help):
			m.showHelp = !m.showHelp
			return m, nil
		case key.Matches(msg, keys.Back):
			if m.showHelp {
				m.showHelp = false
				return m, nil
			}
		}

		if m.showHelp {
			return m, nil
		}

		if m.state == stateDetail {
			return m.updateDetailMsg(msg)
		}
		return m.updateBrowseMsg(msg)
	}

	return m, nil
}

func (m model) updateDetailMsg(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, keys.Back):
			m.state = stateBrowse
			return m, nil
		case key.Matches(msg, keys.Open):
			if m.detailJob != nil {
				openURL(m.detailJob.URL)
			}
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m model) updateBrowseMsg(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if m.searchIn {
			switch {
			case key.Matches(msg, keys.Search), key.Matches(msg, keys.Back):
				m.searchIn = false
				m.input.Blur()
				m.input.SetValue("")
				return m, nil
			case key.Matches(msg, keys.Enter):
				m.keyword = m.input.Value()
				m.page = 1
				m.searchIn = false
				m.input.Blur()
				m.state = stateLoading
				m.loading = true
				return m, m.loadJobs()
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}

		switch {
		case key.Matches(msg, keys.Search):
			m.searchIn = true
			m.input.Focus()
			return m, nil
		case key.Matches(msg, keys.NextPg):
			if m.hasMore {
				m.page++
				m.state = stateLoading
				m.loading = true
				return m, m.loadJobs()
			}
		case key.Matches(msg, keys.PrevPg):
			if m.page > 1 {
				m.page--
				m.state = stateLoading
				m.loading = true
				return m, m.loadJobs()
			}
		case key.Matches(msg, keys.Enter):
			if sel, ok := m.list.SelectedItem().(JobItem); ok {
				m.detailJob = sel.Job
				m.viewport.SetContent(renderDetail(sel.Job))
				m.viewport.GotoTop()
				m.state = stateDetail
			}
			return m, nil
		case key.Matches(msg, keys.Open):
			if sel, ok := m.list.SelectedItem().(JobItem); ok {
				openURL(sel.Job.URL)
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	if m.state == stateBrowse {
		m.updateDetail()
	}
	return m, cmd
}

func (m *model) updateDetail() {
	if sel, ok := m.list.SelectedItem().(JobItem); ok {
		m.detailJob = sel.Job
	} else {
		m.detailJob = nil
	}
}

func (m model) View() tea.View {
	switch m.state {
	case stateLoading:
		return tea.View{Content: m.loadingString(), AltScreen: true}
	case stateBrowse:
		return tea.View{Content: m.browseString(), AltScreen: true}
	case stateDetail:
		return tea.View{Content: m.detailString(), AltScreen: true}
	}
	return tea.View{Content: "", AltScreen: true}
}

func (m model) loadingString() string {
	s := m.spinner.View() + " Loading jobs..."
	return lipgloss.Place(m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		s,
	)
}

func (m model) browseString() string {
	if m.showHelp {
		return m.helpOverlay()
	}

	var b strings.Builder

	if m.searchIn {
		b.WriteString(searchStyle.Render("Search: "+m.input.View()) + "\n")
	} else if m.err != nil {
		b.WriteString(errStyle.Render("Error: "+m.err.Error()) + "\n")
	} else {
		b.WriteString(headerStyle.Render(" find-j-word") + "\n")
	}

	left := leftPanel.Render(m.list.View())
	right := rightPanel.Render(m.detailPane())
	split := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	b.WriteString(split + "\n")

	b.WriteString(m.statusBar())
	b.WriteString("\n")
	b.WriteString(m.help.View(keys))

	return b.String()
}

func (m model) helpOverlay() string {
	s := `Keybindings

  j/↓     next job      s  /     search
  k/↑     previous job  enter    view detail
  n       next page     p        previous page
  o       open URL      esc      back
  ?       toggle help   q        quit

Press ? or esc to close`
	box := helpBox.Render(s)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func (m model) detailPane() string {
	if m.detailJob == nil {
		return ""
	}
	return detailSummary(m.detailJob)
}

func (m model) statusBar() string {
	var b strings.Builder
	info := fmt.Sprintf(" %d jobs · Page %d", len(m.items), m.page)
	if m.keyword != "" {
		info = fmt.Sprintf(" \"%s\" ·", m.keyword) + info
	}
	b.WriteString(info)
	if m.hasMore {
		b.WriteString(" · [n]ext")
	}
	if m.page > 1 {
		b.WriteString(" · [p]rev")
	}
	return statusStyle.Render(b.String())
}

func (m model) detailString() string {
	if m.showHelp {
		return m.helpOverlay()
	}
	if m.detailJob == nil {
		return m.browseString()
	}
	var b strings.Builder
	b.WriteString(headerStyle.Render(" esc: Back  [o] Open in browser") + "\n")
	b.WriteString(m.viewport.View())
	return b.String()
}

func detailSummary(job *models.Job) string {
	var b strings.Builder
	b.WriteString(detailTitle.Render(job.Title) + "\n")
	b.WriteString(detailValue.Render(job.CompanyName) + "\n\n")

	writeField(&b, "Type", job.Type)
	writeField(&b, "Arrangement", job.WorkArrangement)
	writeField(&b, "Location", job.LocationName)
	writeField(&b, "Salary", job.SalaryRange())
	if job.ExperienceMin > 0 || job.ExperienceMax > 0 {
		writeField(&b, "Experience", fmt.Sprintf("%d - %d years", job.ExperienceMin, job.ExperienceMax))
	}

	if len(job.Skills) > 0 {
		b.WriteString(detailSection.Render("Skills") + "\n")
		max := 5
		if len(job.Skills) < max {
			max = len(job.Skills)
		}
		for _, s := range job.Skills[:max] {
			b.WriteString(detailSkill.Render("· " + s) + "\n")
		}
		if len(job.Skills) > max {
			b.WriteString(detailSkill.Render(fmt.Sprintf("· +%d more", len(job.Skills)-max)))
		}
	}

	return b.String()
}

func detailFull(job *models.Job) string {
	var b strings.Builder
	b.WriteString(detailTitle.Render(job.Title) + "\n")
	b.WriteString(detailValue.Render(job.CompanyName) + "\n\n")

	b.WriteString(strings.Repeat("─", 40) + "\n")

	writeField(&b, "Type", job.Type)
	writeField(&b, "Arrangement", job.WorkArrangement)
	writeField(&b, "Location", job.LocationName)
	writeField(&b, "Salary", job.SalaryRange())
	if job.ExperienceMin > 0 || job.ExperienceMax > 0 {
		writeField(&b, "Experience", fmt.Sprintf("%d - %d years", job.ExperienceMin, job.ExperienceMax))
	}
	writeField(&b, "Education", job.EducationLevel)
	if len(job.CreatedAt) >= 10 {
		writeField(&b, "Posted", job.CreatedAt[:10])
	}
	if job.CreatedAt != job.UpdatedAt && len(job.UpdatedAt) >= 10 {
		writeField(&b, "Updated", job.UpdatedAt[:10])
	}
	writeField(&b, "Source", job.Source)

	if job.IsHot {
		writeField(&b, "Hot Listing", "Yes")
	}
	if job.IsApplied {
		writeField(&b, "Applied", "Yes")
	}

	if len(job.Skills) > 0 {
		b.WriteString(detailSection.Render("Skills") + "\n")
		for _, s := range job.Skills {
			b.WriteString(detailSkill.Render("· " + s) + "\n")
		}
	}

	b.WriteString("\n" + strings.Repeat("─", 40) + "\n")
	b.WriteString(detailValue.Render(job.URL) + "\n")
	b.WriteString("\n[o] Open in browser\n")

	return b.String()
}

func writeField(b *strings.Builder, label, value string) {
	if value == "" || value == "0" || value == "-" {
		return
	}
	b.WriteString(detailLabel.Render(label))
	b.WriteString(detailValue.Render(value))
	b.WriteString("\n")
}

func renderDetail(job *models.Job) string {
	md := detailMarkdown(job)
	r := glamRenderer()
	if r == nil {
		return detailFull(job)
	}
	out, err := r.Render(md)
	if err != nil {
		return detailFull(job)
	}
	return out
}

func detailMarkdown(job *models.Job) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# %s\n", job.Title))
	b.WriteString(fmt.Sprintf("**%s**\n\n", job.CompanyName))

	b.WriteString("| | |\n|---|---|\n")
	writeMDLine(&b, "Type", job.Type)
	writeMDLine(&b, "Arrangement", job.WorkArrangement)
	writeMDLine(&b, "Location", job.LocationName)
	writeMDLine(&b, "Salary", job.SalaryRange())
	if job.ExperienceMin > 0 || job.ExperienceMax > 0 {
		writeMDLine(&b, "Experience", fmt.Sprintf("%d - %d years", job.ExperienceMin, job.ExperienceMax))
	}
	writeMDLine(&b, "Education", job.EducationLevel)
	if len(job.CreatedAt) >= 10 {
		writeMDLine(&b, "Posted", job.CreatedAt[:10])
	}
	if job.CreatedAt != job.UpdatedAt && len(job.UpdatedAt) >= 10 {
		writeMDLine(&b, "Updated", job.UpdatedAt[:10])
	}

	if job.IsHot {
		writeMDLine(&b, "Hot", "Yes")
	}

	if len(job.Skills) > 0 {
		b.WriteString("\n## Skills\n")
		for _, s := range job.Skills {
			b.WriteString(fmt.Sprintf("- %s\n", s))
		}
	}

	b.WriteString(fmt.Sprintf("\n---\n[Open in browser](%s)\n", job.URL))
	return b.String()
}

func writeMDLine(b *strings.Builder, label, value string) {
	if value == "" || value == "0" || value == "-" {
		return
	}
	b.WriteString(fmt.Sprintf("| %s | %s |\n", label, value))
}

func openURL(url string) {
	cmds := [][]string{
		{"cmd.exe", "/c", "start", "", url},
		{"xdg-open", url},
		{"gio", "open", url},
		{"sensible-browser", url},
		{"x-www-browser", url},
	}
	for _, a := range cmds {
		if err := exec.Command(a[0], a[1:]...).Start(); err == nil {
			return
		}
	}
}
