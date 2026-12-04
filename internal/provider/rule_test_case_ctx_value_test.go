package provider

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	openapiclient "github.com/impart-security/terraform-provider-impart/internal/apiclient"
)

func TestValidateAssertionsCtxValue(t *testing.T) {
	assertion := func(assertionType, key, condition, location string, expected *string) assertionModel {
		str := func(v string) types.String {
			if v == "" {
				return types.StringNull()
			}

			return types.StringValue(v)
		}
		a := assertionModel{
			MessageIndexes: []types.Int32{types.Int32Value(0)},
			AssertionType:  types.StringValue(assertionType),
			Key:            str(key),
			Condition:      str(condition),
			Location:       str(location),
			Expected:       types.StringNull(),
		}
		if expected != nil {
			a.Expected = types.StringValue(*expected)
		}

		return a
	}
	value, empty := "v", ""

	tests := []struct {
		name      string
		assertion assertionModel
		wantErr   string
	}{
		{"equal with value", assertion("ctx_value", "k", "equal", "", &value), ""},
		{"equal with empty value", assertion("ctx_value", "k", "equal", "", &empty), ""},
		{"exists without value", assertion("ctx_value", "k", "exists", "", nil), ""},
		{"output unchanged", assertion("output", "", "contains", "", &value), ""},
		{"missing key", assertion("ctx_value", "", "equal", "", &value), `The key attribute is required for assertion type "ctx_value"`},
		{"location set", assertion("ctx_value", "k", "exists", "req", nil), `The location attribute is not applicable for assertion type "ctx_value"`},
		{"condition from another type", assertion("ctx_value", "k", "one_of", "", &value), "The condition attribute must be one of"},
		{"missing condition", assertion("ctx_value", "k", "", "", &value), `The condition attribute is required for assertion type "ctx_value"`},
		{"expected with exists", assertion("ctx_value", "k", "exists", "", &value), `The expected attribute is not applicable for condition "exists"`},
		{"empty expected with contains", assertion("ctx_value", "k", "contains", "", &empty), `The expected attribute must be a non-empty string for condition "contains"`},
		{"missing expected with equal", assertion("ctx_value", "k", "equal", "", nil), `The expected attribute is required for condition "equal"`},
		{"key on another type", assertion("output", "k", "contains", "", &value), `The key attribute is not applicable for assertion type "output"`},
		{"missing expected on another type", assertion("output", "", "contains", "", nil), `The expected attribute is required for assertion type "output"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diags := validateAssertions([]assertionModel{tt.assertion})

			var details []string
			for _, d := range diags.Errors() {
				details = append(details, d.Detail())
			}

			if tt.wantErr == "" {
				if len(details) != 0 {
					t.Errorf("unexpected errors: %q", details)
				}

				return
			}

			if len(details) != 1 || !strings.Contains(details[0], tt.wantErr) {
				t.Errorf("errors = %q, want one containing %q", details, tt.wantErr)
			}
		})
	}
}

// TestValidateAssertionsUnknownValues checks that values unknown at
// validation time, such as input variables, pass validation.
func TestValidateAssertionsUnknownValues(t *testing.T) {
	unknown := types.StringUnknown()
	base := func(assertionType string) assertionModel {
		return assertionModel{
			MessageIndexes: []types.Int32{types.Int32Value(0)},
			AssertionType:  types.StringValue(assertionType),
			Key:            types.StringNull(),
			Condition:      types.StringNull(),
			Location:       types.StringNull(),
			Expected:       types.StringNull(),
		}
	}

	tests := []struct {
		name   string
		modify func(a *assertionModel)
		typ    string
	}{
		{"ctx_value condition", func(a *assertionModel) {
			a.Key = types.StringValue("k")
			a.Condition = unknown
			a.Expected = types.StringValue("v")
		}, "ctx_value"},
		{"ctx_value expected", func(a *assertionModel) {
			a.Key = types.StringValue("k")
			a.Condition = types.StringValue("contains")
			a.Expected = unknown
		}, "ctx_value"},
		{"ctx_value key", func(a *assertionModel) { a.Key = unknown; a.Condition = types.StringValue("exists") }, "ctx_value"},
		{"ctx_value location", func(a *assertionModel) {
			a.Key = types.StringValue("k")
			a.Condition = types.StringValue("exists")
			a.Location = unknown
		}, "ctx_value"},
		{"tags condition", func(a *assertionModel) {
			a.Location = types.StringValue("req")
			a.Condition = unknown
			a.Expected = types.StringValue("t")
		}, "tags"},
		{"tags key", func(a *assertionModel) {
			a.Location = types.StringValue("req")
			a.Condition = types.StringValue("contains")
			a.Expected = types.StringValue("t")
			a.Key = unknown
		}, "tags"},
		{"output location", func(a *assertionModel) {
			a.Condition = types.StringValue("contains")
			a.Expected = types.StringValue("x")
			a.Location = unknown
		}, "output"},
		{"status_code expected", func(a *assertionModel) {
			a.Location = types.StringValue("res")
			a.Condition = types.StringValue("equal")
			a.Expected = unknown
		}, "status_code"},
		{"block expected", func(a *assertionModel) { a.Location = types.StringValue("req"); a.Expected = unknown }, "block"},
		{"block condition", func(a *assertionModel) {
			a.Location = types.StringValue("req")
			a.Expected = types.StringValue("true")
			a.Condition = unknown
		}, "block"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := base(tt.typ)
			tt.modify(&a)

			if diags := validateAssertions([]assertionModel{a}); diags.HasError() {
				t.Errorf("unexpected errors: %v", diags.Errors())
			}
		})
	}
}

func TestToRulesTestCasePostBodyCtxValue(t *testing.T) {
	plan := ruleTestCaseModel{
		Name: types.StringValue("ctx-value"),
		Messages: []messageModel{{
			Req: reqModel{URL: types.StringValue("http://example.com"), Method: types.StringValue("GET")},
			Res: resModel{StatusCode: types.Int32Value(200)},
		}},
		Assertions: []assertionModel{
			{
				MessageIndexes: []types.Int32{types.Int32Value(0)},
				AssertionType:  types.StringValue("ctx_value"),
				Key:            types.StringValue("pinj-ip"),
				Condition:      types.StringValue("equal"),
				Expected:       types.StringValue(""),
				Description:    types.StringValue("d"),
			},
			{
				MessageIndexes: []types.Int32{types.Int32Value(0)},
				AssertionType:  types.StringValue("ctx_value"),
				Key:            types.StringValue("pinj-ip"),
				Condition:      types.StringValue("exists"),
				Expected:       types.StringNull(),
				Description:    types.StringNull(),
			},
		},
	}

	body, err := toRulesTestCasePostBody(plan)
	if err != nil {
		t.Fatalf("toRulesTestCasePostBody: %v", err)
	}

	if len(body.Assertions) != 2 {
		t.Fatalf("got %d assertions, want 2", len(body.Assertions))
	}

	equal := body.Assertions[0].RulesTestCaseAssertionCtxValue
	if equal == nil {
		t.Fatal("assertion 0 is not a ctx_value assertion")
	}
	if equal.Key != "pinj-ip" || equal.Condition != "equal" || equal.Expected == nil || *equal.Expected != "" || equal.GetDescription() != "d" {
		t.Errorf("assertion 0 = %+v, want key pinj-ip, condition equal, expected \"\", description d", equal)
	}

	exists := body.Assertions[1].RulesTestCaseAssertionCtxValue
	if exists == nil || exists.Expected != nil {
		t.Errorf("assertion 1 = %+v, want a ctx_value assertion without expected", exists)
	}
}

func TestToRuleTestCaseModelCtxValueExpected(t *testing.T) {
	value := "1.2.3.4"
	ctxValue := func(expected *string) openapiclient.RulesTestCaseAssertion {
		return openapiclient.RulesTestCaseAssertion{RulesTestCaseAssertionCtxValue: &openapiclient.RulesTestCaseAssertionCtxValue{
			MessageIndexes: []int32{0},
			AssertionType:  "ctx_value",
			Key:            "pinj-ip",
			Condition:      "equal",
			Expected:       expected,
		}}
	}
	planned := func(expected types.String) []assertionModel {
		return []assertionModel{{Expected: expected}}
	}

	tests := []struct {
		name     string
		response *string
		plan     []assertionModel
		want     types.String
	}{
		{"value returned", &value, planned(types.StringValue(value)), types.StringValue(value)},
		{"empty value omitted by the API", nil, planned(types.StringValue("")), types.StringValue("")},
		{"no expected planned", nil, planned(types.StringNull()), types.StringNull()},
		{"imported without a plan", nil, nil, types.StringNull()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &openapiclient.RulesTestCase{
				Id:         "id",
				Name:       "ctx-value",
				Assertions: []openapiclient.RulesTestCaseAssertion{ctxValue(tt.response)},
			}

			got := toRuleTestCaseModel(resp, ruleTestCaseModel{Assertions: tt.plan}).Assertions[0]
			if !got.Expected.Equal(tt.want) {
				t.Errorf("Expected = %v, want %v", got.Expected, tt.want)
			}
			if got.Key.ValueString() != "pinj-ip" || got.Condition.ValueString() != "equal" || !got.Location.IsNull() {
				t.Errorf("assertion = %+v, want key pinj-ip, condition equal, no location", got)
			}
		})
	}
}

func TestRuleTestCaseResourceCtxValue(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc-testcase-ctx")
	config := func(assertions string) string {
		return providerConfig + fmt.Sprintf(`
resource "impart_rule_test_case" "test" {
  name = %q
  messages = [
    {
      req = {
        url    = "http://example.com"
        method = "GET"
      }
      res = {
        status_code = 200
      }
    }
  ]
  assertions = %s
}`, name, assertions)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: config(`[
    { message_indexes = [0], assertion_type = "ctx_value", key = "pinj-ip", condition = "equal", expected = "1.2.3.4" },
    { message_indexes = [0], assertion_type = "ctx_value", key = "pinj-ip", condition = "equal", expected = "" },
    { message_indexes = [0], assertion_type = "ctx_value", key = "pinj-ip", condition = "not_exists" }
  ]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("impart_rule_test_case.test", "assertions.#", "3"),
					resource.TestCheckResourceAttr("impart_rule_test_case.test", "assertions.0.key", "pinj-ip"),
					resource.TestCheckResourceAttr("impart_rule_test_case.test", "assertions.0.expected", "1.2.3.4"),
					resource.TestCheckResourceAttr("impart_rule_test_case.test", "assertions.1.expected", ""),
					resource.TestCheckNoResourceAttr("impart_rule_test_case.test", "assertions.2.expected"),
				),
			},
			{
				Config: config(`[
    { message_indexes = [0], assertion_type = "ctx_value", key = "pinj-asn", condition = "contains", expected = "AS" }
  ]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("impart_rule_test_case.test", "assertions.#", "1"),
					resource.TestCheckResourceAttr("impart_rule_test_case.test", "assertions.0.key", "pinj-asn"),
					resource.TestCheckResourceAttr("impart_rule_test_case.test", "assertions.0.condition", "contains"),
				),
			},
		},
	})
}
