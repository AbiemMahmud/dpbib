package core

import "strings"

/* Cut the string into First and Second half, separated by ")." */
func MainCut(s string) (first, second string, found bool) {
	first, second, found = strings.Cut(s, ").")
	if found {
		return
	}

	first, second, found = strings.Cut(s, ") .")
	if found {
		return
	} else {
		found = false
		return
	}
}

/* Trimming the trailing <space>, <period>, <parenthesis>, and <ampersand>
 */
func TrimString(s string) string {
	return strings.Trim(s, " .()&")
}

func TrimSpace(s string) string {
	return strings.Trim(s, " ")
}

/* Transform author string into Author type struct */
func TransformAuthor(author string) Author {
	fCut, sCut, _ := strings.Cut(author, ",")
	var fname, lname string
	if sCut != " " { // author has first and last name
		fname = TrimSpace(sCut)
		lname = TrimSpace(fCut)
	} else { // author only has first name
		fname = TrimSpace(fCut)
	}
	return Author{
		FirstName: fname,
		LastName:  lname,
	}
}
