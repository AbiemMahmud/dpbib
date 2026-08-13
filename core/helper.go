package core

import "strings"

/* Cut the string into First and Second half, separated by ")." */
func mainCut(s string) (first, second string, found bool) {
	first, second, found = strings.Cut(s, ").")
	if found {
		return
	}

	first, second, found = strings.Cut(s, ") .")
	return
}

/* Trimming the trailing <space>, <period>, <parenthesis>, and <ampersand>
 */
func trimString(s string) string {
	return strings.Trim(s, " .()&")
}

func trimSpace(s string) string {
	return strings.Trim(s, " ")
}

/* Transform author string into Author type struct */
func transformAuthor(author string) Author {
	fCut, sCut, _ := strings.Cut(author, ",")
	var fname, lname string
	if sCut != " " { // author has first and last name
		fname = trimSpace(sCut)
		lname = trimSpace(fCut)
	} else { // author only has first name
		fname = trimSpace(fCut)
	}
	return Author{
		FirstName: fname,
		LastName:  lname,
	}
}
