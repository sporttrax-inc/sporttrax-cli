package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/sporttrax-inc/sporttrax-cli/internal/api"
)

type listAchievementTypesArgs struct{}

func registerAchievementTypeTools(s *sdk.Server, client *api.Client) {
	sdk.AddTool(s, &sdk.Tool{
		Name:        "list_achievement_types",
		Annotations: readOnlyToolAnnotations(),
		Description: "List the achievement type catalog (five static types a result can earn: " +
			"personal_record, tied_personal_record, season_record, tied_season_record, " +
			"met_qualifying_standard). Returns {data, count, has_more} where each record has " +
			"(type, abbr, name, description). Use type values with list_results's achievements filter.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, args listAchievementTypesArgs) (*sdk.CallToolResult, any, error) {
		items, err := client.GetData(ctx, "/achievement-types")
		if err != nil {
			return nil, nil, err
		}
		return listResult(api.ListResult{Items: items, HasMore: false})
	})
}
