package tools

type CoinDetails struct {
	Coins    int64
	Username string
}

type LoginDetails struct {
	AuthToken string
	Username  string
}

type DatabaseInterface interface {
	GetUserLoginDetails(username string) *LoginDetails
	GetUserCoins(username string) *CoinDetails
}
