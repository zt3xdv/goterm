# GoTerm

> GoTerm is a cli application that allows you to expose a terminal over a tcp socket much like ssh forwarding TTYIO

## Get Started

1. Build to a binary
```
go build -o goterm
```

2. Create a server
```
./goterm server -p PORT /bin/bash
```

3. Connect to a server
```
./goterm host:port
```

## Things to do

- [ ] Add authentication
- [ ] Better CLI (help command and some improvements)

## License

> Apache-2.0
