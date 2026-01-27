package dnslast

import (
	"context"
	"errors"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnsutil"
)

// GetA builds an A record dns request and sends it to a dns server
// It returns a single ip address and an error
func GetA(targetHostName string, dnsServer string, proto string) (string, error) {
	var ip string

	m := new(dns.Msg)
	dnsutil.SetQuestion(m, dnsutil.Fqdn(targetHostName), dns.TypeA)
	c := new(dns.Client)
	in, _, err := c.Exchange(context.Background(), m, proto, dnsServer+":53")
	if err != nil {
		return ip, err
	}

	if len(in.Answer) == 0 {
		return ip, errors.New("no answer from DNS")
	}

	if t, ok := in.Answer[0].(*dns.A); ok {
		ip = t.A.String()
	} else {
		return "", errors.New("could not cast RR to string")
	}

	return ip, err
}
