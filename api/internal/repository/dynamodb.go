// Package repository acessa o DynamoDB.
//
// Tabela:  PK = event_id
// Índice:  PK = developer_id, SK = timestamp   (projeção ALL)
//
// O porquê está no README, seção "Modelagem do DynamoDB".
package repository

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"ai-usage-tracker/api/internal/config"
	"ai-usage-tracker/api/internal/model"
)

// timestampLayout é o formato gravado no banco. O DynamoDB ordena strings
// caractere por caractere, então o tamanho tem que ser fixo e o fuso sempre UTC;
// senão a ordem alfabética deixa de ser a ordem cronológica.
const timestampLayout = "2006-01-02T15:04:05.000000000Z"

type DynamoDB struct {
	client *dynamodb.Client
	table  string
	index  string
}

func NewDynamoDB(ctx context.Context, cfg config.Config) (*DynamoDB, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("carregar configuração AWS: %w", err)
	}
	client := dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = aws.String(cfg.DynamoDBEndpoint)
	})
	return &DynamoDB{client: client, table: cfg.TableName, index: cfg.DeveloperIndex}, nil
}

// Ping confirma que o DynamoDB responde e que a tabela existe.
func (d *DynamoDB) Ping(ctx context.Context) error {
	_, err := d.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(d.table)})
	if err != nil {
		return fmt.Errorf("acessar tabela %q: %w", d.table, err)
	}
	return nil
}

// Save grava um evento de forma condicional para barrar event_id duplicado (409).
func (d *DynamoDB) Save(ctx context.Context, e model.Event) error {
	_, err := d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(d.table),
		ConditionExpression: aws.String("attribute_not_exists(event_id)"),
		Item: map[string]types.AttributeValue{
			"event_id":     &types.AttributeValueMemberS{Value: e.EventID},
			"developer_id": &types.AttributeValueMemberS{Value: e.DeveloperID},
			"tool":         &types.AttributeValueMemberS{Value: e.Tool},
			"quantity":     &types.AttributeValueMemberN{Value: strconv.FormatFloat(e.Quantity, 'f', -1, 64)},
			"cost_usd":     &types.AttributeValueMemberN{Value: strconv.FormatFloat(e.CostUSD, 'f', -1, 64)},
			"timestamp":    &types.AttributeValueMemberS{Value: e.Timestamp.UTC().Format(timestampLayout)},
		},
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			return model.ErrDuplicateEvent
		}
		return fmt.Errorf("gravar evento %q: %w", e.EventID, err)
	}
	return nil
}

// ListByDeveloper devolve uma página de eventos, do mais recente para o mais antigo.
func (d *DynamoDB) ListByDeveloper(ctx context.Context, developerID string, limit int, nextToken string) (model.EventPage, error) {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(d.table),
		IndexName:              aws.String(d.index),
		KeyConditionExpression: aws.String("developer_id = :dev"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":dev": &types.AttributeValueMemberS{Value: developerID},
		},
		ScanIndexForward: aws.Bool(false),
		Limit:            aws.Int32(int32(limit)),
	}
	if nextToken != "" {
		startKey, err := decodeToken(nextToken, developerID)
		if err != nil {
			return model.EventPage{}, err
		}
		input.ExclusiveStartKey = startKey
	}

	out, err := d.client.Query(ctx, input)
	if err != nil {
		return model.EventPage{}, fmt.Errorf("listar eventos de %q: %w", developerID, err)
	}

	items := make([]model.Event, 0, len(out.Items))
	for _, raw := range out.Items {
		ev, err := unmarshalEvent(raw)
		if err != nil {
			return model.EventPage{}, err
		}
		items = append(items, ev)
	}

	var token string
	if len(out.LastEvaluatedKey) > 0 {
		token, err = encodeToken(out.LastEvaluatedKey)
		if err != nil {
			return model.EventPage{}, err
		}
	}

	return model.EventPage{Items: items, NextToken: token}, nil
}

// ListByMonth devolve TODOS os eventos do mês, paginando até esgotar o resultado.
func (d *DynamoDB) ListByMonth(ctx context.Context, developerID string, month time.Time) ([]model.Event, error) {
	prefix := month.UTC().Format("2006-01")
	input := &dynamodb.QueryInput{
		TableName:              aws.String(d.table),
		IndexName:              aws.String(d.index),
		KeyConditionExpression: aws.String("developer_id = :dev AND begins_with(#ts, :month)"),
		ExpressionAttributeNames: map[string]string{
			"#ts": "timestamp",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":dev":   &types.AttributeValueMemberS{Value: developerID},
			":month": &types.AttributeValueMemberS{Value: prefix},
		},
	}

	var events []model.Event
	paginator := dynamodb.NewQueryPaginator(d.client, input)
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("listar eventos de %q em %s: %w", developerID, prefix, err)
		}
		for _, raw := range out.Items {
			ev, err := unmarshalEvent(raw)
			if err != nil {
				return nil, err
			}
			events = append(events, ev)
		}
	}
	return events, nil
}

func unmarshalEvent(item map[string]types.AttributeValue) (model.Event, error) {
	eventID, err := stringAttr(item, "event_id")
	if err != nil {
		return model.Event{}, err
	}
	tool, err := stringAttr(item, "tool")
	if err != nil {
		return model.Event{}, err
	}
	qty, err := floatAttr(item, "quantity")
	if err != nil {
		return model.Event{}, err
	}
	cost, err := floatAttr(item, "cost_usd")
	if err != nil {
		return model.Event{}, err
	}
	tsRaw, err := stringAttr(item, "timestamp")
	if err != nil {
		return model.Event{}, err
	}
	ts, err := time.Parse(time.RFC3339Nano, tsRaw)
	if err != nil {
		return model.Event{}, fmt.Errorf("timestamp inválido %q no evento %q: %w", tsRaw, eventID, err)
	}
	return model.Event{
		EventID:   eventID,
		Tool:      tool,
		Quantity:  qty,
		CostUSD:   cost,
		Timestamp: ts.UTC(),
	}, nil
}

func stringAttr(item map[string]types.AttributeValue, name string) (string, error) {
	av, ok := item[name]
	if !ok {
		return "", fmt.Errorf("atributo %q ausente no item", name)
	}
	s, ok := av.(*types.AttributeValueMemberS)
	if !ok {
		return "", fmt.Errorf("atributo %q não é string", name)
	}
	return s.Value, nil
}

func floatAttr(item map[string]types.AttributeValue, name string) (float64, error) {
	av, ok := item[name]
	if !ok {
		return 0, fmt.Errorf("atributo %q ausente no item", name)
	}
	n, ok := av.(*types.AttributeValueMemberN)
	if !ok {
		return 0, fmt.Errorf("atributo %q não é número", name)
	}
	v, err := strconv.ParseFloat(n.Value, 64)
	if err != nil {
		return 0, fmt.Errorf("atributo %q inválido (%q): %w", name, n.Value, err)
	}
	return v, nil
}

type pageToken struct {
	EventID     string `json:"event_id"`
	DeveloperID string `json:"developer_id"`
	Timestamp   string `json:"timestamp"`
}

func encodeToken(key map[string]types.AttributeValue) (string, error) {
	eventID, err := stringAttr(key, "event_id")
	if err != nil {
		return "", err
	}
	devID, err := stringAttr(key, "developer_id")
	if err != nil {
		return "", err
	}
	ts, err := stringAttr(key, "timestamp")
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(pageToken{
		EventID:     eventID,
		DeveloperID: devID,
		Timestamp:   ts,
	})
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func decodeToken(token, developerID string) (map[string]types.AttributeValue, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, model.ErrInvalidToken
	}
	var tok pageToken
	if err := json.Unmarshal(raw, &tok); err != nil {
		return nil, model.ErrInvalidToken
	}
	if tok.EventID == "" || tok.DeveloperID == "" || tok.Timestamp == "" || tok.DeveloperID != developerID {
		return nil, model.ErrInvalidToken
	}
	return map[string]types.AttributeValue{
		"event_id":     &types.AttributeValueMemberS{Value: tok.EventID},
		"developer_id": &types.AttributeValueMemberS{Value: tok.DeveloperID},
		"timestamp":    &types.AttributeValueMemberS{Value: tok.Timestamp},
	}, nil
}
