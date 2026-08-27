package cell

import (
	"context"
	"fmt"
	"strings"
)

func HandleDispatch(ctx context.Context, endpoint string, payload []byte) error {
	if strings.TrimSpace(endpoint) == "" {
		return fmt.Errorf("empty Cell endpoint")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return PostOutbound(ctx, endpoint, payload)
}
