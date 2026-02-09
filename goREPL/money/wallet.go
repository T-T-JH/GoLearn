package money

type Wallet struct {
	balance Bitcoin
}

type Bitcoin int

type Deposit interface {
}

type Balance interface {
	Balance() Bitcoin
}