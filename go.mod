module github.com/hashicorp/memberlist

go 1.27

require (
	github.com/armon/go-metrics v0.0.0-20180917152333-f0300d1749da
	github.com/hashicorp/go-msgpack v0.5.3
	github.com/hashicorp/go-multierror v1.0.0
	github.com/hashicorp/go-sockaddr v1.0.7
	github.com/miekg/dns v1.1.26
	github.com/sean-/seed v0.0.0-20170313163322-e2103e2c3529
	github.com/shubhaankar/synctest v0.0.0
)

require (
	github.com/hashicorp/errwrap v1.1.0 // indirect
	github.com/hashicorp/go-immutable-radix v1.3.1 // indirect
	github.com/hashicorp/golang-lru v0.5.0 // indirect
	github.com/pascaldekloe/goe v0.2.0 // indirect
	golang.org/x/crypto v0.17.0 // indirect
	golang.org/x/net v0.10.0 // indirect
	golang.org/x/sys v0.15.0 // indirect
)

replace github.com/shubhaankar/synctest => ../memberlist-synctest
