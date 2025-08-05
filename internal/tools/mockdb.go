package tools

import "time"

// mockDB implements DatabaseInterface
type mockDB struct{}

// Mock login details
var mockLoginDetails = map[string]LoginDetails{
	"alex": {
		AuthToken: "123ABC",
		Username:  "alex",
	},
	"jason": {
		AuthToken: "456DEF",
		Username:  "jason",
	},
	"marie": {
		AuthToken: "789GHI",
		Username:  "marie",
	},
}

// Mock coin details
var mockCoinDetails = map[string]CoinDetails{
	"alex": {
		Coins:    100,
		Username: "alex",
	},
	"jason": {
		Coins:    200,
		Username: "jason",
	},
	"marie": {
		Coins:    300,
		Username: "marie",
	},
}

// NewDatabase returns a mockDB as DatabaseInterface
func NewDatabase() (DatabaseInterface, error) {
	return &mockDB{}, nil
}

// Implement GetUserLoginDetails
func (d *mockDB) GetUserLoginDetails(username string) *LoginDetails {
	time.Sleep(time.Second * 1)
	clientData, ok := mockLoginDetails[username]
	if !ok {
		return nil
	}
	return &clientData
}

// Implement GetUserCoins
func (d *mockDB) GetUserCoins(username string) *CoinDetails {
	time.Sleep(time.Second * 1)
	clientData, ok := mockCoinDetails[username]
	if !ok {
		return nil
	}
	return &clientData
}
