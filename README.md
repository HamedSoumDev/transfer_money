# Wallet Transfer Service

Small Go service to transfer money between wallets.the focus was on dependency injection and safe money handling.

## Dependency Injection

The service layer only depends on the WalletRepository interface (GetByID, Update). So the business logic dont know about the concrete storage — you can swap it for in-memory, a real DB, or a stub.

- In-memory (repository.MemoryRepository): used in tests and in main for the demo. Just a map + mutex.
- Failing repo (repository.FailingRepository): always returns an error. I added it to show that the same WalletService works with different implementations — when you inject this one, transfer fails with an storage error as expected.

Wiring is done in main.go and in tests by building the repo you need and passing it to service.NewWalletService(repo). No framework, just constructor injection wich is enough for this size.

## Money representation

I represented money in the smallest unit (cents) as an int64 inside a domain.Money type. That way we avoid floating-point rounding issues (like 0.1 + 0.2 in float).

- NewMoney(cents): for transfer amounts — it rejects zero or negative and returns ErrInvalidAmount.
- NewMoneyOrZero(cents): for balances, so a new wallet can start at 0.
- All the maths (add, subtract, compare) is in cents. The type is opaque so you cant build invalid values from outside the package.


## How to run ===> go run

## Tests ===> go test ./...
