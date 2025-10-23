package dynamodb

import (
	"context"
	"time"

	"go-contact/internal/domain/entities"
	"go-contact/internal/interfaces/repositories"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
)

// contactItem はDynamoDBに保存するためのモデル
// ドメインエンティティとは分離し、永続化の技術詳細をここに閉じ込める
type contactItem struct {
	ID        string    `dynamodbav:"id"`
	Name      string    `dynamodbav:"name"`
	Email     string    `dynamodbav:"email"`
	Message   string    `dynamodbav:"message"`
	CreatedAt time.Time `dynamodbav:"created_at"`
}

// toDomain はDBモデルをドメインエンティティに変換
func (item *contactItem) toDomain() *entities.Contact {
	return &entities.Contact{
		ID:        item.ID,
		Name:      item.Name,
		Email:     item.Email,
		Message:   item.Message,
		CreatedAt: item.CreatedAt,
	}
}

// fromDomain はドメインエンティティをDBモデルに変換
func fromDomain(contact *entities.Contact) *contactItem {
	return &contactItem{
		ID:        contact.ID,
		Name:      contact.Name,
		Email:     contact.Email,
		Message:   contact.Message,
		CreatedAt: contact.CreatedAt,
	}
}

// ContactRepository はDynamoDB用のお問い合わせリポジトリ実装
type ContactRepository struct {
	client    *dynamodb.Client
	tableName string
}

// インターフェース実装の保証
var _ repositories.ContactRepository = (*ContactRepository)(nil)

// NewContactRepository はDynamoDB用お問い合わせリポジトリを作成
func NewContactRepository(client *dynamodb.Client, tableName string) repositories.ContactRepository {
	return &ContactRepository{
		client:    client,
		tableName: tableName,
	}
}

// Save はお問い合わせを保存
func (r *ContactRepository) Save(ctx context.Context, contact *entities.Contact) error {
	// IDが未設定の場合は生成
	if contact.ID == "" {
		contact.ID = uuid.New().String()
	}

	// ドメインモデルをDBモデルに変換
	dbModel := fromDomain(contact)

	// DBモデルをDynamoDB形式にマーシャル
	item, err := attributevalue.MarshalMap(dbModel)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	return err
}

// FindByID はIDでお問い合わせを取得
func (r *ContactRepository) FindByID(ctx context.Context, id string) (*entities.Contact, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return nil, err
	}

	if result.Item == nil {
		return nil, entities.ErrContactNotFound
	}

	// DynamoDB形式をDBモデルにアンマーシャル
	var dbModel contactItem
	err = attributevalue.UnmarshalMap(result.Item, &dbModel)
	if err != nil {
		return nil, err
	}

	// DBモデルをドメインモデルに変換
	return dbModel.toDomain(), nil
}

// FindAll はすべてのお問い合わせを取得
func (r *ContactRepository) FindAll(ctx context.Context) ([]*entities.Contact, error) {
	result, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String(r.tableName),
	})
	if err != nil {
		return nil, err
	}

	contacts := make([]*entities.Contact, 0, len(result.Items))
	for _, item := range result.Items {
		// DynamoDB形式をDBモデルにアンマーシャル
		var dbModel contactItem
		err = attributevalue.UnmarshalMap(item, &dbModel)
		if err != nil {
			return nil, err
		}
		// DBモデルをドメインモデルに変換
		contacts = append(contacts, dbModel.toDomain())
	}

	return contacts, nil
}
