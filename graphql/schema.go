package graphql

import "github.com/graphql-go/graphql"

var RootQuery = graphql.NewObject(
	graphql.ObjectConfig{
		Name:   "Query",
		Fields: UserQuery,
	},
)

var Schema, _ = graphql.NewSchema(
	graphql.SchemaConfig{
		Query: RootQuery,
	},
)
