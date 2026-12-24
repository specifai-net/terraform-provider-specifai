package provider

import (
	"github.com/aws/aws-sdk-go-v2/aws"
	qstypes "github.com/aws/aws-sdk-go-v2/service/quicksight/types"
)

func makeDefinitionWithDatasets(identifiers ...string) qstypes.DashboardVersionDefinition {
	var decls []qstypes.DataSetIdentifierDeclaration
	for _, id := range identifiers {
		decls = append(decls, qstypes.DataSetIdentifierDeclaration{
			Identifier: aws.String(id),
			DataSetArn: aws.String("arn:aws:quicksight:::dataset/" + id),
		})
	}
	return qstypes.DashboardVersionDefinition{DataSetIdentifierDeclarations: decls}
}

func makeDefinitionWithCalculatedFields(datasets, names []string) qstypes.DashboardVersionDefinition {
	var fields []qstypes.CalculatedField
	for i := range datasets {
		fields = append(fields, qstypes.CalculatedField{
			DataSetIdentifier: aws.String(datasets[i]),
			Name:              aws.String(names[i]),
			Expression:        aws.String("1"),
		})
	}
	return qstypes.DashboardVersionDefinition{CalculatedFields: fields}
}

func makeDefinitionWithColumnConfigs(datasets, columns []string) qstypes.DashboardVersionDefinition {
	var configs []qstypes.ColumnConfiguration
	for i := range datasets {
		configs = append(configs, qstypes.ColumnConfiguration{
			Column: &qstypes.ColumnIdentifier{
				DataSetIdentifier: aws.String(datasets[i]),
				ColumnName:        aws.String(columns[i]),
			},
		})
	}
	return qstypes.DashboardVersionDefinition{ColumnConfigurations: configs}
}

func makeDefinitionWithFilterGroups(ids ...string) qstypes.DashboardVersionDefinition {
	var groups []qstypes.FilterGroup
	for _, id := range ids {
		groups = append(groups, qstypes.FilterGroup{
			FilterGroupId: aws.String(id),
			CrossDataset:  qstypes.CrossDatasetTypesAllDatasets,
		})
	}
	return qstypes.DashboardVersionDefinition{FilterGroups: groups}
}
