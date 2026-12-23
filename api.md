# Search

Params Types:

- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyRegisterType">CompanyRegisterType</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchFilterBaseParam">SearchFilterBaseParam</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchRequestPaginationParam">SearchRequestPaginationParam</a>

Response Types:

- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyLegalForm">CompanyLegalForm</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyRegisterType">CompanyRegisterType</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanySearch">CompanySearch</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanySearchResponseItem">CompanySearchResponseItem</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#Pagination">Pagination</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchAutocompleteCompaniesV1Response">SearchAutocompleteCompaniesV1Response</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchFindInsolvenciesV1Response">SearchFindInsolvenciesV1Response</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchFindPersonV1Response">SearchFindPersonV1Response</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchLookupCompanyByURLResponse">SearchLookupCompanyByURLResponse</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchMatchCompanyV1Response">SearchMatchCompanyV1Response</a>

Methods:

- <code title="get /v1/autocomplete/company">client.Search.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchService.AutocompleteCompaniesV1">AutocompleteCompaniesV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, query <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchAutocompleteCompaniesV1Params">SearchAutocompleteCompaniesV1Params</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchAutocompleteCompaniesV1Response">SearchAutocompleteCompaniesV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="post /v1/search/company">client.Search.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchService.FindCompaniesV1">FindCompaniesV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchFindCompaniesV1Params">SearchFindCompaniesV1Params</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanySearch">CompanySearch</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="post /v1/search/insolvency">client.Search.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchService.FindInsolvenciesV1">FindInsolvenciesV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchFindInsolvenciesV1Params">SearchFindInsolvenciesV1Params</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchFindInsolvenciesV1Response">SearchFindInsolvenciesV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="post /v1/search/person">client.Search.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchService.FindPersonV1">FindPersonV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchFindPersonV1Params">SearchFindPersonV1Params</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchFindPersonV1Response">SearchFindPersonV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v0/search/lookup">client.Search.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchService.LookupCompanyByURL">LookupCompanyByURL</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, query <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchLookupCompanyByURLParams">SearchLookupCompanyByURLParams</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchLookupCompanyByURLResponse">SearchLookupCompanyByURLResponse</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="post /v1/resolve/company">client.Search.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchService.MatchCompanyV1">MatchCompanyV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchMatchCompanyV1Params">SearchMatchCompanyV1Params</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#SearchMatchCompanyV1Response">SearchMatchCompanyV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>

# Company

Response Types:

- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyAddress">CompanyAddress</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyCapital">CompanyCapital</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyDocument">CompanyDocument</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetDetailsV1Response">CompanyGetDetailsV1Response</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetOwnersV1Response">CompanyGetOwnersV1Response</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyName">CompanyName</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyOwnerLegalPerson">CompanyOwnerLegalPerson</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyOwnerNaturalPerson">CompanyOwnerNaturalPerson</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyPurpose">CompanyPurpose</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyRegister">CompanyRegister</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyRelationType">CompanyRelationType</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#EntityType">EntityType</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#MergedReportRow">MergedReportRow</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#MergedReportTable">MergedReportTable</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#ReportRow">ReportRow</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#ReportTable">ReportTable</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#RepresentationRole">RepresentationRole</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#Source">Source</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetContactV0Response">CompanyGetContactV0Response</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetFinancialsV1Response">CompanyGetFinancialsV1Response</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetHistoricalOwnersV1Response">CompanyGetHistoricalOwnersV1Response</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetHoldingsV1Response">CompanyGetHoldingsV1Response</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetUbosV1Response">CompanyGetUbosV1Response</a>

Methods:

- <code title="get /v0/company/{company_id}/contact">client.Company.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyService.GetContactV0">GetContactV0</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, companyID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetContactV0Response">CompanyGetContactV0Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/company/{company_id}">client.Company.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyService.GetDetailsV1">GetDetailsV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, companyID <a href="https://pkg.go.dev/builtin#string">string</a>, query <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetDetailsV1Params">CompanyGetDetailsV1Params</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetDetailsV1Response">CompanyGetDetailsV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/company/{company_id}/financials">client.Company.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyService.GetFinancialsV1">GetFinancialsV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, companyID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetFinancialsV1Response">CompanyGetFinancialsV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/company/{company_id}/owners/historical">client.Company.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyService.GetHistoricalOwnersV1">GetHistoricalOwnersV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, companyID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetHistoricalOwnersV1Response">CompanyGetHistoricalOwnersV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/company/{company_id}/holdings">client.Company.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyService.GetHoldingsV1">GetHoldingsV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, companyID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetHoldingsV1Response">CompanyGetHoldingsV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/company/{company_id}/owners">client.Company.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyService.GetOwnersV1">GetOwnersV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, companyID <a href="https://pkg.go.dev/builtin#string">string</a>, query <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetOwnersV1Params">CompanyGetOwnersV1Params</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetOwnersV1Response">CompanyGetOwnersV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/company/{company_id}/ubo">client.Company.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyService.GetUbosV1">GetUbosV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, companyID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#CompanyGetUbosV1Response">CompanyGetUbosV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>

# Document

Response Types:

- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#Document">Document</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#DocumentGetRealtimeV1Response">DocumentGetRealtimeV1Response</a>

Methods:

- <code title="get /v1/document/{document_id}">client.Document.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#DocumentService.GetCachedV1">GetCachedV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, documentID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#Document">Document</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/document">client.Document.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#DocumentService.GetRealtimeV1">GetRealtimeV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, query <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#DocumentGetRealtimeV1Params">DocumentGetRealtimeV1Params</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#DocumentGetRealtimeV1Response">DocumentGetRealtimeV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>

# Person

Response Types:

- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#PersonGetDetailsV1Response">PersonGetDetailsV1Response</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#PersonGetHoldingsV1Response">PersonGetHoldingsV1Response</a>

Methods:

- <code title="get /v1/person/{person_id}">client.Person.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#PersonService.GetDetailsV1">GetDetailsV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, personID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#PersonGetDetailsV1Response">PersonGetDetailsV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/person/{person_id}/holdings">client.Person.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#PersonService.GetHoldingsV1">GetHoldingsV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, personID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#PersonGetHoldingsV1Response">PersonGetHoldingsV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>

# Monitor

Response Types:

- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#MonitorNewResponse">MonitorNewResponse</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#MonitorListResponse">MonitorListResponse</a>

Methods:

- <code title="post /v1/monitor">client.Monitor.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#MonitorService.New">New</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#MonitorNewParams">MonitorNewParams</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#MonitorNewResponse">MonitorNewResponse</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/monitor">client.Monitor.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#MonitorService.List">List</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#MonitorListResponse">MonitorListResponse</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="delete /v1/monitor/{entity_id}">client.Monitor.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#MonitorService.Delete">Delete</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, entityID <a href="https://pkg.go.dev/builtin#string">string</a>) <a href="https://pkg.go.dev/builtin#error">error</a></code>

# Transparenzregister

Response Types:

- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterListCredentialsV1Response">TransparenzregisterListCredentialsV1Response</a>

Methods:

- <code title="delete /v1/transparenzregister/credentials/{name}">client.Transparenzregister.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterService.DeleteCredentialsV1">DeleteCredentialsV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, name <a href="https://pkg.go.dev/builtin#string">string</a>) <a href="https://pkg.go.dev/builtin#error">error</a></code>
- <code title="get /v1/transparenzregister/credentials">client.Transparenzregister.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterService.ListCredentialsV1">ListCredentialsV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterListCredentialsV1Response">TransparenzregisterListCredentialsV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="post /v1/transparenzregister/credentials">client.Transparenzregister.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterService.SetCredentialsV1">SetCredentialsV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterSetCredentialsV1Params">TransparenzregisterSetCredentialsV1Params</a>) <a href="https://pkg.go.dev/builtin#error">error</a></code>

## Extract

Response Types:

- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterDocument">TransparenzregisterDocument</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterExtract">TransparenzregisterExtract</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterGroup">TransparenzregisterGroup</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterReport">TransparenzregisterReport</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterStatusFlags">TransparenzregisterStatusFlags</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterUbo">TransparenzregisterUbo</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterUboInterest">TransparenzregisterUboInterest</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterUboNaturalPerson">TransparenzregisterUboNaturalPerson</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterValidity">TransparenzregisterValidity</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterValidityPoint">TransparenzregisterValidityPoint</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterExtractNewV1Response">TransparenzregisterExtractNewV1Response</a>

Methods:

- <code title="post /v1/transparenzregister/extracts">client.Transparenzregister.Extract.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterExtractService.NewV1">NewV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, params <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterExtractNewV1Params">TransparenzregisterExtractNewV1Params</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterExtractNewV1Response">TransparenzregisterExtractNewV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/transparenzregister/extracts/{extract_id}">client.Transparenzregister.Extract.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterExtractService.GetV1">GetV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, extractID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#TransparenzregisterExtract">TransparenzregisterExtract</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>

# Usage

Response Types:

- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#UsageGetCreditsV1Response">UsageGetCreditsV1Response</a>

Methods:

- <code title="get /v1/credits">client.Usage.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#UsageService.GetCreditsV1">GetCreditsV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#UsageGetCreditsV1Response">UsageGetCreditsV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>

# Insolvency

Response Types:

- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#InsolvencyAdministrationKind">InsolvencyAdministrationKind</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#InsolvencyDebtorKind">InsolvencyDebtorKind</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#InsolvencyProceedingKind">InsolvencyProceedingKind</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#InsolvencyStatus">InsolvencyStatus</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#InsolvencyGetDetailsV1Response">InsolvencyGetDetailsV1Response</a>

Methods:

- <code title="get /v1/insolvency/{insolvency_id}">client.Insolvency.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#InsolvencyService.GetDetailsV1">GetDetailsV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, insolvencyID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#InsolvencyGetDetailsV1Response">InsolvencyGetDetailsV1Response</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>

# Job

Params Types:

- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#JobDocumentCategory">JobDocumentCategory</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#JobType">JobType</a>

Response Types:

- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#Job">Job</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#JobDocumentCategory">JobDocumentCategory</a>
- <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#JobType">JobType</a>

Methods:

- <code title="post /v1/jobs">client.Job.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#JobService.NewV1">NewV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, body <a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#JobNewV1Params">JobNewV1Params</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#Job">Job</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
- <code title="get /v1/jobs/{job_id}">client.Job.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#JobService.GetV1">GetV1</a>(ctx <a href="https://pkg.go.dev/context">context</a>.<a href="https://pkg.go.dev/context#Context">Context</a>, jobID <a href="https://pkg.go.dev/builtin#string">string</a>) (\*<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2">openregister</a>.<a href="https://pkg.go.dev/github.com/oregister/openregister-go/v2#Job">Job</a>, <a href="https://pkg.go.dev/builtin#error">error</a>)</code>
