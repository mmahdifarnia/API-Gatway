package scalar

import (
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// MarshalTime converts a protobuf Timestamp to a GraphQL Time scalar
func MarshalTime(t *timestamppb.Timestamp) graphql.Marshaler {
	if t == nil {
		return graphql.Null
	}

	return graphql.WriterFunc(func(w io.Writer) {
		// Convert protobuf timestamp to Go time
		goTime := t.AsTime()
		// Format as RFC3339 string and quote it for JSON
		io.WriteString(w, strconv.Quote(goTime.Format(time.RFC3339)))
	})
}

// UnmarshalTime converts a GraphQL Time scalar to a protobuf Timestamp
func UnmarshalTime(v interface{}) (*timestamppb.Timestamp, error) {
	switch v := v.(type) {
	case string:
		// Parse the RFC3339 string
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return nil, fmt.Errorf("invalid time format: %v", err)
		}
		// Convert to protobuf timestamp
		return timestamppb.New(t), nil
	case time.Time:
		// Direct time.Time conversion
		return timestamppb.New(v), nil
	default:
		return nil, fmt.Errorf("cannot convert %T to protobuf Timestamp", v)
	}
}
