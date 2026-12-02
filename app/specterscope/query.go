package main

import "regexp"

var queryOK = regexp.MustCompile(`^[A-Za-z0-9=&_.,-]{1,200}$`)

// extraQuery turns the SPECTER_QUERY environment variable into extra page options such as "motion=show&skin=cat".
// It is for trying things out and for measuring; anything outside plain letters, digits and = & _ . , - is dropped whole.
func extraQuery(v string) string {
	if !queryOK.MatchString(v) {
		return ""
	}
	return "&" + v
}
