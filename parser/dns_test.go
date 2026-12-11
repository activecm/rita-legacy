package parser

import (
	"testing"

	"github.com/activecm/rita-legacy/parser/parsetypes"
	"github.com/activecm/rita-legacy/util"
	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestParseDNSEntrySkipsReverseLookups(t *testing.T) {
	fsTest := filter{
		internal: util.ParseSubnets([]string{"10.0.0.0/8"}),
	}

	testCases := []struct {
		query    string
		recorded bool
		msg      string
	}{
		{"www.activecountermeasures.com", true, "regular domains should be recorded"},
		{"1.100.55.10.in-addr.arpa", false, "IPv4 reverse lookups should not be recorded"},
		{"b.a.9.8.7.6.5.0.4.0.0.0.3.0.0.0.2.0.0.0.1.0.0.0.0.0.0.0.1.2.3.4.ip6.arpa", false, "IPv6 reverse lookups should not be recorded"},
		{"B.A.9.8.7.6.5.0.4.0.0.0.3.0.0.0.2.0.0.0.1.0.0.0.0.0.0.0.1.2.3.4.IP6.ARPA", false, "reverse lookup check should be case insensitive"},
	}

	for _, test := range testCases {
		retVals := newParseResults()
		entry := &parsetypes.DNS{
			Source:      "10.55.100.111",
			Destination: "10.55.100.1",
			Query:       test.query,
			QTypeName:   "PTR",
		}

		parseDNSEntry(entry, fsTest, retVals, log.New())

		_, inExplodedDNS := retVals.ExplodedDNSMap[test.query]
		_, inHostnames := retVals.HostnameMap[test.query]
		assert.Equal(t, test.recorded, inExplodedDNS, test.msg)
		assert.Equal(t, test.recorded, inHostnames, test.msg)
	}
}
