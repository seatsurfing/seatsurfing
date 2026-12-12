package test

import (
	"strings"
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

func TestValidEmails(t *testing.T) {
	inputs := []string{
		"user@example.com",
		"user.name@example.com",
		"user+tag@example.org",
		"user_name@sub.domain.de",
		"u@example.io",
		"confluence-user@company.com",
	}
	for _, input := range inputs {
		CheckTestBool(t, ValidateEmail(input), true)
	}
}

func TestInvalidEmails(t *testing.T) {
	inputs := []string{
		"",
		"notanemail",
		"missing@tld",
		"@nodomain.com",
		"no space@example.com",
		"double@@example.com",
		"user@",
		strings.Repeat("a", 250) + "@example.com",
	}
	for _, input := range inputs {
		CheckTestBool(t, ValidateEmail(input), false)
	}
}

func TestValidPasswords(t *testing.T) {
	inputs := []string{
		"Abc!1234",
		"Abcdefg!1",
		"aB!aaa1a",
		"Ä#üöaa1aaa",
		"Sea!surf1ng",
	}
	for _, input := range inputs {
		CheckTestBool(t, ValidatePassword(input), true)
	}
}

func TestInvalidPasswords(t *testing.T) {
	inputs := []string{
		"SHORT1!",
		"alllowercase!",
		"ALLUPPERCASE!",
		"NoSpecialChar1",
		"",
	}
	for _, input := range inputs {
		CheckTestBool(t, ValidatePassword(input), false)
	}
}

func TestValidHumanNames(t *testing.T) {
	inputs := []string{
		"John",
		"Jane Doe",
		"O'Brien",
		"Anne-Marie",
		"St. John",
		"Müller",
		"José",
		"山田太郎",
		"Ångström Lab",
		"Room 42",
	}
	for _, input := range inputs {
		CheckTestBool(t, IsValidHumanName(input), true)
	}
}

func TestInvalidHumanNames(t *testing.T) {
	inputs := []string{
		"",
		"A",
		strings.Repeat("A", 65),
		"Invalid<Name>",
		"Name@Domain",
		"Name\nWithNewline",
		"Name\tWithTab",
		"Name!Exclamation",
		"Name#Hash",
		" Peter",
		"Peter ",
		"   Peter   ",
		"@@@",
		"Name@@@Suffix",
		"prefix@@@",
	}
	for _, input := range inputs {
		CheckTestBool(t, IsValidHumanName(input), false)
	}
}

func TestValidBookingSubjects(t *testing.T) {
	inputs := []string{
		"",
		"Meeting",
		"Team Sync",
		"abc",
		"Interview with @@candidate",
		"Subject with two @ chars @@",
	}
	for _, input := range inputs {
		CheckTestBool(t, IsValidBookingSubject(input), true)
	}
}

func TestInvalidBookingSubjects(t *testing.T) {
	inputs := []string{
		"a",
		"ab",
		"@@@",
		"prefix@@@suffix",
		"meeting @@@",
	}
	for _, input := range inputs {
		CheckTestBool(t, IsValidBookingSubject(input), false)
	}
}

func TestValidOrgNames(t *testing.T) {
	inputs := []string{
		"Acme Corp",
		"Müller & Söhne",
		"Tech+Media GmbH",
		"Company (Int'l)",
		"Startup #42",
		"user@company",
		"Best-Org!",
		"Division_A",
		"Ångström Lab",
	}
	for _, input := range inputs {
		CheckTestBool(t, IsValidOrgName(input), true)
	}
}

func TestInvalidOrgNames(t *testing.T) {
	inputs := []string{
		"",
		"A",
		strings.Repeat("A", 65),
		"Name\nWithNewline",
		"Name\tWithTab",
	}
	for _, input := range inputs {
		CheckTestBool(t, IsValidOrgName(input), false)
	}
}

func TestValidLocationNames(t *testing.T) {
	inputs := []string{
		"Location 1",
		"A",
		" A ",
		"Büro München (3. OG)",
		strings.Repeat("A", 128),
	}
	for _, input := range inputs {
		CheckTestBool(t, IsValidLocationName(input), true)
	}
}

func TestInvalidLocationNames(t *testing.T) {
	inputs := []string{
		"",
		"   ",
		"\t\n ",
		strings.Repeat("A", 129),
	}
	for _, input := range inputs {
		CheckTestBool(t, IsValidLocationName(input), false)
	}
}

func TestValidRoleNames(t *testing.T) {
	inputs := []string{
		"Group Manager",
		"admin",
		"Team_Lead",
		"Read-Only",
		"Rolle Nr 3",
		"Ångström",
		strings.Repeat("A", 128),
	}
	for _, input := range inputs {
		CheckTestBool(t, ValidateRoleName(input), true)
	}
}

func TestInvalidRoleNames(t *testing.T) {
	inputs := []string{
		"",
		"   ",
		strings.Repeat("A", 129),
		"Manager!",
		"Team (A)",
		"a.b",
		"user@company",
		"Name\nWithNewline",
		"Name\tWithTab",
		" Manager",
		"Manager ",
		" Manager ",
	}
	for _, input := range inputs {
		CheckTestBool(t, ValidateRoleName(input), false)
	}
}

func TestValidWeekdaysLists(t *testing.T) {
	inputs := []string{
		"0",
		"6",
		"0,1,2,3,4,5,6",
		"1,3,5",
		"0,6",
	}
	for _, input := range inputs {
		CheckTestBool(t, IsValidWeekdaysList(input), true)
	}
}

func TestInvalidWeekdaysLists(t *testing.T) {
	inputs := []string{
		"",
		"7",
		"-1",
		"1,1",
		"2,1",
		"0,1,2,3,4,5,6,6",
		"abc",
		"1,",
		",1",
		"1, 2",
		"0,1,2,3,4,5,60",
	}
	for _, input := range inputs {
		CheckTestBool(t, IsValidWeekdaysList(input), false)
	}
}

func TestValidDomains(t *testing.T) {
	inputs := []string{
		"example.com",
		"sub.domain.de",
		"a-b.example.co.uk",
	}
	for _, input := range inputs {
		CheckTestBool(t, ValidateDomain(input), true)
	}
}

func TestInvalidDomains(t *testing.T) {
	inputs := []string{
		"",
		"nodot",
		"127.0.0.1",
		"169.254.169.254",
		"10.0.0.5",
		"::1",
		"2001:db8::1",
		"-leading.example.com",
		strings.Repeat("a", 254) + ".com",
	}
	for _, input := range inputs {
		CheckTestBool(t, ValidateDomain(input), false)
	}
}

func TestValidURLs(t *testing.T) {
	inputs := []string{
		"https://example.com",
		"https://example.com/logo.png?v=1",
		"HTTPS://example.com/logo.svg",
		"https://example.com/logout?post_logout_redirect_uri={logoutRedirectUri}",
	}
	for _, input := range inputs {
		CheckTestBool(t, true, ValidateURL(input))
	}
}

func TestInvalidURLs(t *testing.T) {
	inputs := []string{
		"",
		"http://example.com/logo.png",
		"HTTP://example.com/logo.png",
		"javascript://example.com/%0aalert(document.domain)",
		"JavaScript://example.com/%0aalert(1)",
		"javascript:alert(1)",
		"data://example.com/text/html,hi",
		"ftp://example.com/logo.png",
		"//example.com/logo.png",
		"/logo.png",
		"https://",
		"https://example.com/" + strings.Repeat("a", 256),
	}
	for _, input := range inputs {
		CheckTestBool(t, false, ValidateURL(input))
	}
}

func TestValidGUIDs(t *testing.T) {
	inputs := []string{
		"8a9f2e4c-1b3d-4f5a-9c7e-0d2b4f6a8c1e",
		"00000000-0000-0000-0000-000000000000",
	}
	for _, input := range inputs {
		CheckTestBool(t, true, ValidateGUID(input))
	}
}

func TestInvalidGUIDs(t *testing.T) {
	inputs := []string{
		"",
		"not-a-uuid",
		"8A9F2E4C-1B3D-4F5A-9C7E-0D2B4F6A8C1E",
		"8a9f2e4c-1b3d-4f5a-9C7e-0d2b4f6a8c1e",
		"{8a9f2e4c-1b3d-4f5a-9c7e-0d2b4f6a8c1e}",
		"8a9f2e4c1b3d4f5a9c7e0d2b4f6a8c1e",
	}
	for _, input := range inputs {
		CheckTestBool(t, false, ValidateGUID(input))
	}
}

func TestValidServiceAccountUsernames(t *testing.T) {
	inputs := []string{
		"sa@test.com",
		"api-client",
		"Booking Sync",
	}
	for _, input := range inputs {
		CheckTestBool(t, true, ValidateServiceAccountUsername(input))
	}
}

func TestInvalidServiceAccountUsernames(t *testing.T) {
	inputs := []string{
		"",
		"   ",
		" api-client",
		"api-client ",
		" api-client ",
		"\tapi-client",
		"api-client\n",
	}
	for _, input := range inputs {
		CheckTestBool(t, false, ValidateServiceAccountUsername(input))
	}
}
