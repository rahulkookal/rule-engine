package rules

import "rahulkookal.com/rule-engine/internal/domain"

type IPWhitelistRule struct {
	AllowedIPs map[string]struct{}
}

func NewIPWhitelistRule(ips []string) IPWhitelistRule {
	allowed := make(map[string]struct{}, len(ips))
	for _, ip := range ips {
		allowed[ip] = struct{}{}
	}

	return IPWhitelistRule{AllowedIPs: allowed}
}

func (r IPWhitelistRule) Evaluate(ctx domain.Context) domain.Result {
	if _, ok := r.AllowedIPs[ctx.IP]; !ok {
		return domain.Result{
			Reject: true,
			Reason: "IP not whitelisted",
		}
	}

	return domain.Result{
		Score:  0,
		Reason: "IP whitelisted",
	}
}
