package main

import (
	"context"
	"errors"
	"net/netip"
	"testing"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnstest"
	"codeberg.org/miekg/dns/dnsutil"
)

func query(t *testing.T, lookup lookupFunc, name string, qtype uint16) *dns.Msg {
	t.Helper()
	h := newHandler("banna", 5, lookup)
	cancel, addr, err := dnstest.UDPServer(":0", func(s *dns.Server) { s.Handler = h })
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()

	m := dnsutil.SetQuestion(new(dns.Msg), name, qtype)
	r, err := dns.Exchange(context.Background(), m, "udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestAnyNameGetsTargetIP(t *testing.T) {
	want := netip.MustParseAddr("172.0.97.4")
	lookup := func(_ context.Context, host string) ([]netip.Addr, error) {
		if host != "banna" {
			t.Errorf("looked up %q, want banna", host)
		}
		return []netip.Addr{want}, nil
	}

	for _, name := range []string{"example.com.", "foo.bar.internal.", "banna."} {
		r := query(t, lookup, name, dns.TypeA)
		if r.Rcode != dns.RcodeSuccess || len(r.Answer) != 1 {
			t.Fatalf("%s: rcode %d, answers %v", name, r.Rcode, r.Answer)
		}
		a, ok := r.Answer[0].(*dns.A)
		if !ok || a.Addr != want || a.Hdr.Name != name || a.Hdr.TTL != 5 {
			t.Fatalf("%s: got %v", name, r.Answer[0])
		}
	}
}

func TestNonANoData(t *testing.T) {
	lookup := func(context.Context, string) ([]netip.Addr, error) {
		t.Error("lookup should not be called for AAAA")
		return nil, nil
	}
	r := query(t, lookup, "example.com.", dns.TypeAAAA)
	if r.Rcode != dns.RcodeSuccess || len(r.Answer) != 0 {
		t.Fatalf("rcode %d, answers %v", r.Rcode, r.Answer)
	}
}

func TestLookupFailureServfail(t *testing.T) {
	lookup := func(context.Context, string) ([]netip.Addr, error) {
		return nil, errors.New("no such host")
	}
	r := query(t, lookup, "example.com.", dns.TypeA)
	if r.Rcode != dns.RcodeServerFailure {
		t.Fatalf("rcode %d, want SERVFAIL", r.Rcode)
	}
}
