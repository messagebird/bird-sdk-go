package bird

type EmailCompetitiveService struct {
	resource
	Brands      *EmailCompetitiveBrandsService
	Declaration *EmailCompetitiveDeclarationService
	Watchlist   *EmailCompetitiveWatchlistService
}

type EmailCompetitiveDeclarationService struct {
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
