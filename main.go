// Command minima is a tiny DNS server for docker compose. It answers every A
// query, whatever the name, with the current IPv4 address(es) of one target
// host, typically a compose service name such as "banna" resolved through
// Docker's embedded DNS.
//
// Usage:
//
//	minima -target banna [-listen :8953] [-ttl 5]
//
// Flags:
//
//	-target  host to resolve, e.g. "banna" (required)
//	-listen  address to listen on, UDP and TCP (default ":8953")
//	-ttl     TTL of the answers in seconds (default 5)
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/netip"
	"os"
	"os/signal"
	"syscall"
	"time"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnsutil"
)

// lookupFunc resolves a host to its IPv4 addresses.
type lookupFunc func(ctx context.Context, host string) ([]netip.Addr, error)

func systemLookup(ctx context.Context, host string) ([]netip.Addr, error) {
	return net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
}

// newHandler returns a handler that answers A queries for any name with the
// addresses of target. The target is resolved on every query, so a container
// that is recreated with a new IP is picked up immediately. Other query types
// get an empty NOERROR answer, so clients asking for AAAA fall back to A.
func newHandler(target string, ttl uint32, lookup lookupFunc) dns.HandlerFunc {
	return func(ctx context.Context, w dns.ResponseWriter, r *dns.Msg) {
		name, qtype := dnsutil.Question(r)
		dnsutil.SetReply(r)

		if qtype == dns.TypeA {
			ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
			addrs, err := lookup(ctx, target)
			cancel()
			if err != nil {
				log.Printf("resolve %s: %v", target, err)
				r.Rcode = dns.RcodeServerFailure
			}
			for _, a := range addrs {
				a = a.Unmap()
				if !a.Is4() {
					continue
				}
				rr := &dns.A{Hdr: dns.Header{Name: name, Class: dns.ClassINET, TTL: ttl}}
				rr.Addr = a
				r.Answer = append(r.Answer, rr)
			}
		}

		if _, err := io.Copy(w, r); err != nil {
			log.Printf("write reply: %v", err)
		}
	}
}

func main() {
	target := flag.String("target", "", "host to resolve, e.g. banna (required)")
	listen := flag.String("listen", ":8953", "address to listen on, UDP and TCP")
	ttl := flag.Uint("ttl", 5, "TTL of the answers in seconds")
	flag.Parse()

	if *target == "" {
		fmt.Fprintln(os.Stderr, "-target is required, e.g. -target banna")
		flag.Usage()
		os.Exit(2)
	}
	if *ttl > math.MaxUint32 {
		log.Fatalf("invalid -ttl %d: must fit in 32 bits", *ttl)
	}

	dns.HandleFunc(".", newHandler(*target, uint32(*ttl), systemLookup))

	var servers []*dns.Server
	errc := make(chan error, 2)
	for _, network := range []string{"udp", "tcp"} {
		srv := dns.NewServer()
		srv.Addr = *listen
		srv.Net = network
		servers = append(servers, srv)
		go func() { errc <- srv.ListenAndServe() }()
	}
	log.Printf("minima: answering A queries with %s on %s (udp+tcp)", *target, *listen)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	select {
	case s := <-sig:
		log.Printf("received %v, shutting down", s)
	case err := <-errc:
		log.Printf("server error: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, srv := range servers {
		srv.Shutdown(ctx)
	}
}
