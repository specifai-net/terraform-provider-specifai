package provider

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestJsonToNormalizedDefinitionJson(t *testing.T) {
	inputString := `
{
  "Sheets": [
    {
      "ContentType": "INTERACTIVE",
      "Layouts": [],
      "Name": "KPI",
      "ParameterControls": [],
      "SheetControlLayouts": [],
      "SheetId": "5e34bd0d-ce5e-4f35-8514-f347c60c8262",
      "Visuals": []
    },
    {
      "ContentType": "INTERACTIVE",
      "Layouts": [],
      "Name": "Risico-address",
      "ParameterControls": [],
      "SheetControlLayouts": [],
      "SheetId": "ed10dba4-fc18-4d50-a094-687a1bfcbb14",
      "Visuals": []
    },
    {
      "ContentType": "INTERACTIVE",
      "Layouts": [],
      "Name": "Medewerkers",
      "ParameterControls": [],
      "SheetControlLayouts": [],
      "SheetId": "7b354836-d5fa-4e98-bd6d-cc660e4b85cf",
      "Visuals": []
    },
    {
      "ContentType": "INTERACTIVE",
      "Layouts": [],
      "Name": "Prestatiedashboard",
      "ParameterControls": [],
      "SheetControlLayouts": [],
      "SheetId": "0f0edfa3-2438-4684-8b82-f4a91f4661a4",
      "Visuals": []
    },
    {
      "ContentType": "INTERACTIVE",
      "Layouts": [],
      "Name": " Diensten",
      "ParameterControls": [],
      "SheetControlLayouts": [],
      "SheetId": "36caa6ca-4e2f-4c02-b245-eaf5de88305c",
      "Visuals": []
    },
    {
      "ContentType": "INTERACTIVE",
      "FilterControls": [],
      "Layouts": [],
      "Name": "Opbrengsten alarmopvolgingen",
      "ParameterControls": [],
      "SheetControlLayouts": [],
      "SheetId": "0bd34c47-576b-4a1f-a7b8-ac7c315817b8",
      "Visuals": []
    },
    {
      "ContentType": "INTERACTIVE",
      "FilterControls": [],
      "Layouts": [],
      "Name": "Barcodes",
      "ParameterControls": [],
      "SheetControlLayouts": [],
      "SheetId": "af0427ef-384c-4956-bcbb-b2388002ec9e",
      "Visuals": []
    },
    {
      "ContentType": "INTERACTIVE",
      "Layouts": [],
      "Name": "(Demo) Bezetting",
      "ParameterControls": [],
      "SheetControlLayouts": [],
      "SheetId": "2df82fe4-586f-488f-af7a-254733d8fd70",
      "Visuals": []
    }
  ]
}
`
	bytes := []byte(inputString)
	definition, err := JsonToNormalizedDefinition(bytes)
	if err != nil {
		t.Errorf(`Parsing return error %#q`, err)
	}
	var sheetNames []string
	for _, sheet := range definition.Sheets {
		sheetNames = append(sheetNames, *sheet.Name)
	}
	expectedNames := []string{"KPI", "Risico-address", "Medewerkers", "Prestatiedashboard", " Diensten", "Opbrengsten alarmopvolgingen", "Barcodes", "(Demo) Bezetting"}
	if !reflect.DeepEqual(sheetNames, expectedNames) {
		t.Errorf(`Mismatch sheets order, expected %v get %v`, expectedNames, sheetNames)
	}
}

func TestMaybeStringValue_NonNil(t *testing.T) {
	s := "hello"
	result := MaybeStringValue(&s)
	if result.IsNull() {
		t.Error("expected non-null value")
	}
	if result.ValueString() != "hello" {
		t.Errorf("expected 'hello', got %s", result.ValueString())
	}
}

func TestMaybeStringValue_Nil(t *testing.T) {
	result := MaybeStringValue(nil)
	if !result.IsNull() {
		t.Errorf("expected null value, got %s", result.ValueString())
	}
}

func TestSafeStringCompare(t *testing.T) {
	a := "apple"
	b := "banana"

	if SafeStringCompare(&a, &b) >= 0 {
		t.Error("expected apple < banana")
	}
	if SafeStringCompare(&b, &a) <= 0 {
		t.Error("expected banana > apple")
	}
	if SafeStringCompare(&a, &a) != 0 {
		t.Error("expected equal strings to return 0")
	}
	if SafeStringCompare(nil, &b) >= 0 {
		t.Error("expected nil < non-nil")
	}
	if SafeStringCompare(&a, nil) <= 0 {
		t.Error("expected non-nil > nil")
	}
}

func TestWaitForCondition_SucceedsImmediately(t *testing.T) {
	calls := 0
	err := WaitForCondition(context.Background(), 5*time.Second, func() (bool, error) {
		calls++
		return true, nil
	})
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if calls != 1 {
		t.Errorf("expected 1 call, got %d", calls)
	}
}

func TestWaitForCondition_ReturnsError(t *testing.T) {
	sentinel := errors.New("something failed")
	err := WaitForCondition(context.Background(), 5*time.Second, func() (bool, error) {
		return false, sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error, got %v", err)
	}
}

func TestWaitForCondition_Timeout(t *testing.T) {
	err := WaitForCondition(context.Background(), 10*time.Millisecond, func() (bool, error) {
		return false, nil
	})
	var timeoutErr *TimeoutError
	if !errors.As(err, &timeoutErr) {
		t.Errorf("expected TimeoutError, got %v", err)
	}
}

func TestNormalizeDefinition_SortsDataSetIdentifierDeclarations(t *testing.T) {
	def := makeDefinitionWithDatasets("z-dataset", "a-dataset", "m-dataset")
	NormalizeDefinition(&def)
	ids := make([]string, len(def.DataSetIdentifierDeclarations))
	for i, d := range def.DataSetIdentifierDeclarations {
		ids[i] = *d.Identifier
	}
	expected := []string{"a-dataset", "m-dataset", "z-dataset"}
	if !reflect.DeepEqual(ids, expected) {
		t.Errorf("expected %v, got %v", expected, ids)
	}
}

func TestNormalizeDefinition_SortsCalculatedFields_ByDatasetThenName(t *testing.T) {
	def := makeDefinitionWithCalculatedFields(
		[]string{"ds-b", "ds-a", "ds-a"},
		[]string{"field-x", "field-z", "field-a"},
	)
	NormalizeDefinition(&def)
	type pair struct{ ds, name string }
	got := make([]pair, len(def.CalculatedFields))
	for i, f := range def.CalculatedFields {
		got[i] = pair{*f.DataSetIdentifier, *f.Name}
	}
	expected := []pair{{"ds-a", "field-a"}, {"ds-a", "field-z"}, {"ds-b", "field-x"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("expected %v, got %v", expected, got)
	}
}

func TestNormalizeDefinition_SortsColumnConfigurations(t *testing.T) {
	def := makeDefinitionWithColumnConfigs(
		[]string{"ds-b", "ds-a", "ds-a"},
		[]string{"col-x", "col-z", "col-a"},
	)
	NormalizeDefinition(&def)
	type pair struct{ ds, col string }
	got := make([]pair, len(def.ColumnConfigurations))
	for i, c := range def.ColumnConfigurations {
		got[i] = pair{*c.Column.DataSetIdentifier, *c.Column.ColumnName}
	}
	expected := []pair{{"ds-a", "col-a"}, {"ds-a", "col-z"}, {"ds-b", "col-x"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("expected %v, got %v", expected, got)
	}
}

func TestNormalizeDefinition_SortsFilterGroups(t *testing.T) {
	def := makeDefinitionWithFilterGroups("fg-z", "fg-a", "fg-m")
	NormalizeDefinition(&def)
	ids := make([]string, len(def.FilterGroups))
	for i, fg := range def.FilterGroups {
		ids[i] = *fg.FilterGroupId
	}
	expected := []string{"fg-a", "fg-m", "fg-z"}
	if !reflect.DeepEqual(ids, expected) {
		t.Errorf("expected %v, got %v", expected, ids)
	}
}

func TestNormalizeDefinition_NilIsNoop(t *testing.T) {
	// Should not panic
	NormalizeDefinition(nil)
}
