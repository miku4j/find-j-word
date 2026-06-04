package scraper

const glintsSearchQuery = `query searchJobsV3(
  $CountryCode: String
  $LocationIds: [UUID!]
  $page: Int
  $pageSize: Int
  $includeExternalJobs: Boolean
  $keyword: String
) {
  searchJobsV3(
    countryCode: $CountryCode
    locationIds: $LocationIds
    paging: {page: $page, pageSize: $pageSize}
    includeExternalJobs: $includeExternalJobs
    keyword: $keyword
  ) {
    __typename
    expInfo
    hasMore
    jobsCount
    jobsInPage {
      __typename
      id
      title
      city
      citySubDivision
      createdAt
      educationLevel
      fraudReportFlag
      isApplied
      isHot
      jobSource
      maxYearsOfExperience
      minYearsOfExperience
      shouldShowSalary
      source
      status
      traceInfo
      type
      updatedAt
      workArrangementOption
      company {
        __typename
        id
        brandName
        isVIP
        logo
        name
        status
        IndustryId
        industry {
          __typename
          id
          name
        }
        verificationTier {
          __typename
          type
          userName
        }
      }
      country {
        __typename
        code
        name
      }
      hierarchicalJobCategory {
        __typename
        id
        level
        name
        children
        parents {
          __typename
          id
          level
          name
        }
      }
      location {
        __typename
        id
        level
        name
        slug
        formattedName
        administrativeLevelName
        latitude
        longitude
        parents {
          __typename
          id
          level
          name
          slug
          formattedName
          administrativeLevelName
          CountryCode
          parents {
            __typename
            level
            slug
            formattedName
          }
        }
      }
      salaries {
        __typename
        id
        minAmount
        maxAmount
        CurrencyCode
        salaryMode
        salaryType
      }
      skills {
        __typename
        mustHave
        skill {
          __typename
          id
          name
        }
      }
    }
  }
}`
