package dynamodb

import (
	"context"
	"errors"
	"fmt"

	"github.com/RicardoEmm/course-management/internal/domain"
	"github.com/RicardoEmm/course-management/internal/keys"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const (
	gsi1Name           = "GSI1"
	attrTitle          = "title"
	attrCategory       = "category"
	attrInstructorName = "instructor_name"
	attrStatus         = "status"
)

type CourseRepository struct {
	client    *dynamodb.Client
	tableName string
}

// NewCourseRepository builds a repository bound to the given client and table.
func NewCourseRepository(client *dynamodb.Client, tableName string) domain.CourseRepository {
	return &CourseRepository{client: client, tableName: tableName}
}

// Create inserts a new course. It fails with domain.ErrCourseAlreadyExists
// if an item with the same primary key is already stored.
func (c *CourseRepository) Create(ctx context.Context, course *domain.Course) (*domain.Course, error) {
	k := keys.CourseKeys(course.CourseID, course.Category, course.Status)

	item, err := attributevalue.MarshalMap(course)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrMarshal, err)
	}

	item["PK"] = &types.AttributeValueMemberS{Value: k.PK}
	item["SK"] = &types.AttributeValueMemberS{Value: k.SK}
	item["GSI1PK"] = &types.AttributeValueMemberS{Value: k.GSI1PK}
	item["GSI1SK"] = &types.AttributeValueMemberS{Value: k.GSI1SK}

	_, err = c.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(c.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(PK)"),
	})
	if err != nil {
		if isConditionFailed(err) {
			return nil, domain.ErrCourseAlreadyExists
		}
		return nil, fmt.Errorf("couldn't add course to table: %w", err)
	}

	return course, nil
}

// Delete removes a course by ID. It returns domain.ErrCourseNotFound if the
// course does not exist.
func (c *CourseRepository) Delete(ctx context.Context, id string) error {
	_, err := c.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(c.tableName),
		Key:       primaryKey(id),
		// Without this condition DeleteItem silently succeeds on missing items.
		ConditionExpression: aws.String("attribute_exists(PK)"),
	})
	if err != nil {
		if isConditionFailed(err) {
			return domain.ErrCourseNotFound
		}
		return fmt.Errorf("couldn't delete course: %w", err)
	}

	return nil
}

// GetCourse fetches a single course by ID. It returns
// domain.ErrCourseNotFound if there is no such course.
func (c *CourseRepository) GetCourse(ctx context.Context, id string) (*domain.Course, error) {
	result, err := c.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(c.tableName),
		Key:       primaryKey(id),
	})
	if err != nil {
		return nil, fmt.Errorf("couldn't get course: %w", err)
	}

	if result.Item == nil {
		return nil, domain.ErrCourseNotFound
	}

	var course domain.Course
	if err := attributevalue.UnmarshalMap(result.Item, &course); err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUnmarshal, err)
	}

	return &course, nil
}

// ListByCategory returns only the ACTIVE courses of the given category,
// querying GSI1 and following pagination until all results are collected.
func (c *CourseRepository) ListByCategory(ctx context.Context, category string) ([]domain.Course, error) {
	keyExp := expression.Key("GSI1PK").Equal(expression.Value(keys.CategoryPK(category))).
		And(expression.Key("GSI1SK").BeginsWith(keys.StatusPrefix(keys.StatusActive)))

	exp, err := expression.NewBuilder().WithKeyCondition(keyExp).Build()
	if err != nil {
		return nil, fmt.Errorf("couldn't build query expression: %w", err)
	}

	paginator := dynamodb.NewQueryPaginator(c.client, &dynamodb.QueryInput{
		TableName:                 aws.String(c.tableName),
		IndexName:                 aws.String(gsi1Name),
		KeyConditionExpression:    exp.KeyCondition(),
		ExpressionAttributeNames:  exp.Names(),
		ExpressionAttributeValues: exp.Values(),
	})

	var courses []domain.Course
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("couldn't query courses by category: %w", err)
		}

		var batch []domain.Course
		if err := attributevalue.UnmarshalListOfMaps(page.Items, &batch); err != nil {
			return nil, fmt.Errorf("%w: %w", domain.ErrUnmarshal, err)
		}
		courses = append(courses, batch...)
	}

	return courses, nil
}

// Update overwrites the mutable fields of an existing course. It returns
// domain.ErrCourseNotFound if the course does not exist.
func (c *CourseRepository) Update(ctx context.Context, course *domain.Course) (*domain.Course, error) {
	k := keys.CourseKeys(course.CourseID, course.Category, course.Status)

	update := expression.
		Set(expression.Name(attrTitle), expression.Value(course.Title)).
		Set(expression.Name(attrCategory), expression.Value(course.Category)).
		Set(expression.Name(attrInstructorName), expression.Value(course.InstructorName)).
		Set(expression.Name(attrStatus), expression.Value(course.Status)).
		Set(expression.Name("GSI1PK"), expression.Value(k.GSI1PK)).
		Set(expression.Name("GSI1SK"), expression.Value(k.GSI1SK))

	cond := expression.AttributeExists(expression.Name("PK"))

	expr, err := expression.NewBuilder().
		WithUpdate(update).
		WithCondition(cond).
		Build()
	if err != nil {
		return nil, fmt.Errorf("couldn't build update expression: %w", err)
	}

	_, err = c.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 aws.String(c.tableName),
		Key:                       primaryKey(course.CourseID),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		if isConditionFailed(err) {
			return nil, domain.ErrCourseNotFound
		}
		return nil, fmt.Errorf("couldn't update course: %w", err)
	}

	return course, nil
}

// primaryKey builds the table's primary key (PK + SK) for a course.
// It only needs the course ID, since neither PK nor SK depend on the category.
func primaryKey(courseID string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: keys.CoursePK(courseID)},
		"SK": &types.AttributeValueMemberS{Value: keys.CourseSK},
	}
}

// isConditionFailed reports whether err was caused by a failed
// ConditionExpression (e.g. attribute_exists / attribute_not_exists).
func isConditionFailed(err error) bool {
	var ccf *types.ConditionalCheckFailedException
	return errors.As(err, &ccf)
}
