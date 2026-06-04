package scraper

const glintsSearchQuery = `query searchJobsV3($data: JobSearchConditionInput!) {
  searchJobsV3(data: $data) {
    jobsInPage {
      id
      title
      workArrangementOption
      status
      createdAt
      updatedAt
      isHot
      isApplied
      shouldShowSalary
      educationLevel
      type
      fraudReportFlag
      company {
        ...CompanyFields
      }
      citySubDivision {
        id
        name
      }
      city {
        ...CityFields
      }
      country {
        ...CountryFields
      }
      salaries {
        ...SalaryFields
      }
      location {
        ...LocationFields
      }
      minYearsOfExperience
      maxYearsOfExperience
      source
      jobSource
      hierarchicalJobCategory {
        id
        level
        name
        children {
          name
          level
          id
        }
        parents {
          id
          level
          name
        }
      }
      skills {
        skill {
          id
          name
        }
        mustHave
      }
      traceInfo
    }
    expInfo
    hasMore
  }
}

fragment CompanyFields on Company {
  id
  name
  brandName
  logo
  status
  isVIP
  IndustryId
  industry {
    id
    name
  }
  verificationTier {
    type
    userName
  }
}

fragment CityFields on City {
  id
  name
}

fragment CountryFields on Country {
  code
  name
}

fragment SalaryFields on JobSalary {
  id
  salaryType
  salaryMode
  maxAmount
  minAmount
  CurrencyCode
}

fragment LocationFields on HierarchicalLocation {
  id
  name
  administrativeLevelName
  formattedName
  level
  slug
  latitude
  longitude
  parents {
    id
    name
    administrativeLevelName
    formattedName
    level
    slug
    CountryCode: countryCode
    parents {
      level
      formattedName
      slug
    }
  }
}`
