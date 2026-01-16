package dns

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/miekg/dns"
	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/logger"
)

// ResolveFull performs comprehensive DNS resolution with all record types
func (e *Engine) ResolveFull(ctx context.Context, domain string) (*types.DNSRecords, error) {
	records := &types.DNSRecords{}

	// Resolve A records
	aIPs, aTTL, err := e.queryWithTTL(ctx, domain, dns.TypeA)
	if err == nil {
		records.A = aIPs
	}

	// Resolve AAAA records
	aaaaIPs, _, err := e.queryWithTTL(ctx, domain, dns.TypeAAAA)
	if err == nil {
		records.AAAA = aaaaIPs
	}

	// Resolve CNAME chain
	cnameChain, err := e.resolveCNAMEChain(ctx, domain, 10) // Max 10 hops
	if err == nil {
		records.CNAME = cnameChain
	}

	// Resolve MX records
	mxRecords, err := e.resolveMX(ctx, domain)
	if err == nil {
		records.MX = mxRecords
	}

	// Resolve TXT records
	txtRecords, err := e.resolveTXT(ctx, domain)
	if err == nil {
		records.TXT = txtRecords
	}

	// Resolve NS records
	nsRecords, err := e.resolveNS(ctx, domain)
	if err == nil {
		records.NS = nsRecords
	}

	// Resolve SRV records (common services)
	srvRecords, err := e.resolveSRV(ctx, domain)
	if err == nil {
		records.SRV = srvRecords
	}

	// Check for SOA record
	soaRecord, err := e.resolveSOA(ctx, domain)
	if err == nil {
		records.SOA = soaRecord
	}

	// Check for DNSSEC
	records.DNSSEC = e.checkDNSSEC(ctx, domain)

	return records, nil
}

// queryWithTTL performs a DNS query and returns IPs with TTL
func (e *Engine) queryWithTTL(ctx context.Context, domain string, qtype uint16) ([]string, uint32, error) {
	resolver := e.getNextResolver()
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), qtype)

	var ips []string
	var ttl uint32

	queryCtx, cancel := context.WithTimeout(ctx, time.Duration(e.config.DNS.Timeout)*time.Second)
	defer cancel()

	r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
	if err != nil {
		return nil, 0, err
	}

	if r.Rcode != dns.RcodeSuccess {
		return nil, 0, fmt.Errorf("DNS query failed with code %d", r.Rcode)
	}

	// Extract IPs and TTL
	for _, answer := range r.Answer {
		switch qtype {
		case dns.TypeA:
			if a, ok := answer.(*dns.A); ok {
				ips = append(ips, a.A.String())
				if ttl == 0 {
					ttl = a.Hdr.Ttl
				}
			}
		case dns.TypeAAAA:
			if aaaa, ok := answer.(*dns.AAAA); ok {
				ips = append(ips, aaaa.AAAA.String())
				if ttl == 0 {
					ttl = aaaa.Hdr.Ttl
				}
			}
		}
	}

	return ips, ttl, nil
}

// resolveCNAMEChain resolves full CNAME chain recursively
func (e *Engine) resolveCNAMEChain(ctx context.Context, domain string, maxHops int) ([]string, error) {
	var chain []string
	visited := make(map[string]bool)
	current := domain
	hopCount := 0

	for hopCount < maxHops {
		// Prevent infinite loops
		if visited[current] {
			return chain, fmt.Errorf("CNAME loop detected")
		}
		visited[current] = true

		resolver := e.getNextResolver()
		msg := new(dns.Msg)
		msg.SetQuestion(dns.Fqdn(current), dns.TypeCNAME)

		queryCtx, cancel := context.WithTimeout(ctx, time.Duration(e.config.DNS.Timeout)*time.Second)
		r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
		cancel()

		if err != nil {
			break
		}

		if r.Rcode != dns.RcodeSuccess {
			break
		}

		var cnameTarget string
		for _, answer := range r.Answer {
			if cname, ok := answer.(*dns.CNAME); ok {
				cnameTarget = strings.TrimSuffix(cname.Target, ".")
				chain = append(chain, cnameTarget)
				current = cnameTarget
				hopCount++
				break
			}
		}

		if cnameTarget == "" {
			break // No more CNAME records
		}
	}

	return chain, nil
}

// resolveMX resolves MX records
func (e *Engine) resolveMX(ctx context.Context, domain string) ([]types.MXRecord, error) {
	resolver := e.getNextResolver()
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), dns.TypeMX)

	queryCtx, cancel := context.WithTimeout(ctx, time.Duration(e.config.DNS.Timeout)*time.Second)
	defer cancel()

	r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
	if err != nil {
		return nil, err
	}

	if r.Rcode != dns.RcodeSuccess {
		return nil, fmt.Errorf("MX query failed with code %d", r.Rcode)
	}

	var mxRecords []types.MXRecord
	for _, answer := range r.Answer {
		if mx, ok := answer.(*dns.MX); ok {
			mxRecords = append(mxRecords, types.MXRecord{
				Priority: int(mx.Preference),
				Host:     strings.TrimSuffix(mx.Mx, "."),
			})
		}
	}

	return mxRecords, nil
}

// resolveTXT resolves TXT records
func (e *Engine) resolveTXT(ctx context.Context, domain string) ([]string, error) {
	resolver := e.getNextResolver()
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), dns.TypeTXT)

	queryCtx, cancel := context.WithTimeout(ctx, time.Duration(e.config.DNS.Timeout)*time.Second)
	defer cancel()

	r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
	if err != nil {
		return nil, err
	}

	if r.Rcode != dns.RcodeSuccess {
		return nil, fmt.Errorf("TXT query failed with code %d", r.Rcode)
	}

	var txtRecords []string
	for _, answer := range r.Answer {
		if txt, ok := answer.(*dns.TXT); ok {
			// TXT records can be split across multiple strings
			txtValue := strings.Join(txt.Txt, "")
			txtRecords = append(txtRecords, txtValue)
		}
	}

	return txtRecords, nil
}

// resolveNS resolves NS records
func (e *Engine) resolveNS(ctx context.Context, domain string) ([]string, error) {
	resolver := e.getNextResolver()
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), dns.TypeNS)

	queryCtx, cancel := context.WithTimeout(ctx, time.Duration(e.config.DNS.Timeout)*time.Second)
	defer cancel()

	r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
	if err != nil {
		return nil, err
	}

	if r.Rcode != dns.RcodeSuccess {
		return nil, fmt.Errorf("NS query failed with code %d", r.Rcode)
	}

	var nsRecords []string
	for _, answer := range r.Answer {
		if ns, ok := answer.(*dns.NS); ok {
			nsRecords = append(nsRecords, strings.TrimSuffix(ns.Ns, "."))
		}
	}

	return nsRecords, nil
}

// resolveSRV resolves SRV records for common services
func (e *Engine) resolveSRV(ctx context.Context, domain string) ([]types.SRVRecord, error) {
	// Common SRV service prefixes
	services := []string{"_ldap._tcp", "_kerberos._tcp", "_http._tcp", "_https._tcp"}
	var srvRecords []types.SRVRecord

	for _, service := range services {
		srvDomain := fmt.Sprintf("%s.%s", service, domain)
		resolver := e.getNextResolver()
		msg := new(dns.Msg)
		msg.SetQuestion(dns.Fqdn(srvDomain), dns.TypeSRV)

		queryCtx, cancel := context.WithTimeout(ctx, 2*time.Second) // Shorter timeout for SRV
		r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
		cancel()

		if err != nil {
			continue
		}

		if r.Rcode != dns.RcodeSuccess {
			continue
		}

		for _, answer := range r.Answer {
			if srv, ok := answer.(*dns.SRV); ok {
				srvRecords = append(srvRecords, types.SRVRecord{
					Priority: int(srv.Priority),
					Weight:   int(srv.Weight),
					Port:     int(srv.Port),
					Target:   strings.TrimSuffix(srv.Target, "."),
				})
			}
		}
	}

	if len(srvRecords) == 0 {
		return nil, fmt.Errorf("no SRV records found")
	}

	return srvRecords, nil
}

// resolveSOA resolves SOA record
func (e *Engine) resolveSOA(ctx context.Context, domain string) (*types.SOARecord, error) {
	resolver := e.getNextResolver()
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), dns.TypeSOA)

	queryCtx, cancel := context.WithTimeout(ctx, time.Duration(e.config.DNS.Timeout)*time.Second)
	defer cancel()

	r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
	if err != nil {
		return nil, err
	}

	if r.Rcode != dns.RcodeSuccess {
		return nil, fmt.Errorf("SOA query failed with code %d", r.Rcode)
	}

	for _, answer := range r.Answer {
		if soa, ok := answer.(*dns.SOA); ok {
			return &types.SOARecord{
				NS:      strings.TrimSuffix(soa.Ns, "."),
				MBox:    strings.TrimSuffix(soa.Mbox, "."),
				Serial:  soa.Serial,
				Refresh: soa.Refresh,
				Retry:   soa.Retry,
				Expire:  soa.Expire,
				MinTTL:  soa.Minttl,
			}, nil
		}
	}

	return nil, fmt.Errorf("no SOA record found")
}

// checkDNSSEC checks if DNSSEC is enabled (passive check only)
func (e *Engine) checkDNSSEC(ctx context.Context, domain string) bool {
	resolver := e.getNextResolver()
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), dns.TypeA)
	msg.SetEdns0(4096, true) // Enable EDNS0 with DO bit (DNSSEC OK)

	queryCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
	if err != nil {
		return false
	}

	// Check for RRSIG records (DNSSEC signature)
	for _, answer := range r.Answer {
		if _, ok := answer.(*dns.RRSIG); ok {
			return true
		}
	}

	// Check for NSEC/NSEC3 in authority section
	for _, ns := range r.Ns {
		if _, ok := ns.(*dns.NSEC); ok {
			return true
		}
		if _, ok := ns.(*dns.NSEC3); ok {
			return true
		}
	}

	return false
}

// ExtractSubdomainsFromTXT extracts subdomains from SPF, DKIM, DMARC records (exported)
func (e *Engine) ExtractSubdomainsFromTXT(txtRecords []string, rootDomain string) []string {
	return e.extractSubdomainsFromTXT(txtRecords, rootDomain)
}

// extractSubdomainsFromTXT extracts subdomains from SPF, DKIM, DMARC records
func (e *Engine) extractSubdomainsFromTXT(txtRecords []string, rootDomain string) []string {
	var extracted []string
	seen := make(map[string]bool)

	for _, txt := range txtRecords {
		txt = strings.ToLower(txt)

		// SPF records
		if strings.HasPrefix(txt, "v=spf1") {
			// Extract include: and redirect= mechanisms
			parts := strings.Fields(txt)
			for _, part := range parts {
				if strings.HasPrefix(part, "include:") {
					domain := strings.TrimPrefix(part, "include:")
					domain = strings.TrimSuffix(domain, ".")
					if !seen[domain] {
						extracted = append(extracted, domain)
						seen[domain] = true
					}
				}
				if strings.HasPrefix(part, "redirect=") {
					domain := strings.TrimPrefix(part, "redirect=")
					domain = strings.TrimSuffix(domain, ".")
					if !seen[domain] {
						extracted = append(extracted, domain)
						seen[domain] = true
					}
				}
			}
		}

		// DKIM records
		if strings.Contains(txt, "dkim") {
			// Look for domain= in DKIM records
			if idx := strings.Index(txt, "domain="); idx != -1 {
				remainder := txt[idx+7:]
				parts := strings.Fields(remainder)
				if len(parts) > 0 {
					domain := strings.TrimSuffix(parts[0], ";")
					domain = strings.TrimSuffix(domain, ".")
					if !seen[domain] {
						extracted = append(extracted, domain)
						seen[domain] = true
					}
				}
			}
		}

		// DMARC records
		if strings.HasPrefix(txt, "v=dmarc1") {
			// Extract rua= and ruf= email domains
			parts := strings.Fields(txt)
			for _, part := range parts {
				if strings.HasPrefix(part, "rua=") || strings.HasPrefix(part, "ruf=") {
					email := strings.TrimPrefix(part, "rua=")
					email = strings.TrimPrefix(email, "ruf=")
					if idx := strings.Index(email, "@"); idx != -1 {
						domain := email[idx+1:]
						domain = strings.TrimSuffix(domain, ";")
						domain = strings.TrimSuffix(domain, ".")
						if !seen[domain] {
							extracted = append(extracted, domain)
							seen[domain] = true
						}
					}
				}
			}
		}
	}

	return extracted
}
