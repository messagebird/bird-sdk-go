package bird

type EmailCompetitiveService struct {
	resource
	Brands      *EmailCompetitiveBrandsService
	Declaration *EmailCompetitiveDeclarationService
	Explore     *EmailCompetitiveExploreService
	Watchlist   *EmailCompetitiveWatchlistService
}

type EmailCompetitiveDeclarationService struct {
	resource
}

type EmailCompetitiveExploreService struct {
	resource
	Brands     *EmailCompetitiveExploreBrandsService
	Campaigns  *EmailCompetitiveExploreCampaignsService
	Companies  *EmailCompetitiveExploreCompaniesService
	Domains    *EmailCompetitiveExploreDomainsService
	Industries *EmailCompetitiveExploreIndustriesService
	IPs        *EmailCompetitiveExploreIPsService
	IPRanges   *EmailCompetitiveExploreIPRangesService
}

type EmailCompetitiveExploreBrandsService struct {
	resource
}

type EmailCompetitiveExploreIPsService struct {
	resource
}

type EmailCompetitiveExploreIPRangesService struct {
	resource
	Total *EmailCompetitiveExploreIPRangesTotalService
	IPs   *EmailCompetitiveExploreIPRangesIPsService
}

type EmailCompetitiveExploreIPRangesTotalService struct {
	resource
}

type EmailCompetitiveExploreIPRangesIPsService struct {
	resource
}

type EmailCompetitiveExploreCampaignsService struct {
	resource
}

type EmailCompetitiveExploreDomainsService struct {
	resource
	Campaigns          *EmailCompetitiveExploreDomainsCampaignsService
	CompetingAudiences *EmailCompetitiveExploreDomainsCompetingAudiencesService
	Measures           *EmailCompetitiveExploreDomainsMeasuresService
	Overlap            *EmailCompetitiveExploreDomainsOverlapService
}

type EmailCompetitiveExploreDomainsCampaignsService struct {
	resource
}

type EmailCompetitiveExploreDomainsCompetingAudiencesService struct {
	resource
}

type EmailCompetitiveExploreDomainsMeasuresService struct {
	resource
}

type EmailCompetitiveExploreDomainsOverlapService struct {
	resource
}

type EmailCompetitiveExploreCompaniesService struct {
	resource
	Brands *EmailCompetitiveExploreCompaniesBrandsService
}

type EmailCompetitiveExploreCompaniesBrandsService struct {
	resource
}

type EmailCompetitiveExploreIndustriesService struct {
	resource
	Brands *EmailCompetitiveExploreIndustriesBrandsService
}

type EmailCompetitiveExploreIndustriesBrandsService struct {
	resource
}

type EmailCompetitiveBrandsService struct {
	resource
}

type EmailCompetitiveWatchlistService struct {
	resource
	Brands *EmailCompetitiveWatchlistBrandsService
}

type EmailCompetitiveWatchlistBrandsService struct {
	resource
	Campaigns *EmailCompetitiveWatchlistBrandsCampaignsService
}

type EmailCompetitiveWatchlistBrandsCampaignsService struct {
	resource
}
