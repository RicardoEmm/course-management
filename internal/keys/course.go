package keys

import "strings"

const (
	// CourseSK is the sort key shared by every course item.
	// A course has a single METADATA item, so the SK is constant.
	CourseSK = "METADATA"

	// StatusActive is the status value used to filter listings.
	StatusActive = "active"
)

// CoursePK returns the partition key of a course item.
func CoursePK(courseID string) string {
	return "COURSE#" + courseID
}

// CategoryPK returns the GSI1 partition key that groups courses by category.
func CategoryPK(category string) string {
	return "CATEGORY#" + category
}

// StatusPrefix returns the GSI1 sort key prefix for a given status,
// e.g. "STATUS#ACTIVE#". It is meant to be used with begins_with.
//
// The status is upper-cased here, in a single place, so a domain value such
// as "active" can never drift out of sync with the "ACTIVE" stored in the key
// (which would make courses silently disappear from listings).
func StatusPrefix(status string) string {
	return "STATUS#" + strings.ToUpper(status) + "#"
}

// CourseKeys builds every key of a course item: the primary key (PK/SK)
// and the GSI1 keys used to list courses by category and status.
//
// Call it again whenever category or status change, so the GSI entry
// stays consistent with the item.
//
// DynamoKeys is defined elsewhere in this package.
func CourseKeys(courseID, category, status string) DynamoKeys {
	return DynamoKeys{
		PK:     CoursePK(courseID),
		SK:     CourseSK,
		GSI1PK: CategoryPK(category),
		GSI1SK: StatusPrefix(status) + "COURSE#" + courseID,
	}
}
