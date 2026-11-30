package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestE2EConsoleSummary(t *testing.T) {
	s := &e2eSuite{
		report:  E2EReport{Run: "test-run", Protocol: "passed", Resources: map[string]string{"group_id": "20"}, Retained: []string{"group:20"}},
		results: map[string]E2EResult{},
	}
	for _, def := range Definitions() {
		s.results[def.Name] = E2EResult{Tool: def.Name, Status: "passed"}
	}
	var output bytes.Buffer
	if err := s.finish(&output); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"test-run", "group_id: 20", "保留资源: group:20", "21/21 passed"} {
		if !strings.Contains(output.String(), expected) {
			t.Errorf("命令行缺少结果：%s", expected)
		}
	}

	s.report.Results = nil
	s.results[Definitions()[0].Name] = E2EResult{Tool: Definitions()[0].Name, Status: "failed", Detail: "模拟失败原因"}
	output.Reset()
	if err := s.finish(&output); err == nil {
		t.Fatal("失败测试不得返回成功")
	}
	if !strings.Contains(output.String(), "模拟失败原因") {
		t.Fatal("命令行未输出失败原因")
	}
}

func TestE2EResponseID(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
		want  string
	}{
		{name: "largest uint64 string", value: "18446744073709551615", want: "18446744073709551615"},
		{name: "largest safe JSON integer", value: float64(9007199254740991), want: "9007199254740991"},
		{name: "unsafe JSON integer", value: float64(9007199254740992)},
		{name: "out of range string", value: "18446744073709551616"},
		{name: "fraction", value: float64(1.5)},
		{name: "negative", value: float64(-1)},
		{name: "zero", value: "0"},
		{name: "missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := requireID(map[string]any{"group_id": tc.value}, "group_id")
			if got != tc.want || (err != nil) != (tc.want == "") {
				t.Fatalf("requireID() = %q, %v, want %q", got, err, tc.want)
			}
		})
	}
}

func TestE2EMessageIDMatchesAccount(t *testing.T) {
	response := map[string]any{"msgids": []any{
		nil,
		map[string]any{"user": "other", "msgid": "21"},
		map[string]any{"user": "Fixture-User", "msgid": "42"},
	}}
	if got, err := requireMessageID(response, "fixture-user"); got != "42" || err != nil {
		t.Fatalf("requireMessageID() = %q, %v, want 42", got, err)
	}
	if got, err := requireMessageID(response, "missing"); got != "" || err == nil {
		t.Fatalf("requireMessageID() = %q, %v, want missing account error", got, err)
	}
}

func TestE2ERequiresCompleteServerError(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input error
		valid bool
	}{
		{name: "complete error", input: errors.New(`{"errcode":7,"errmsg":"denied","trans_id":"fixture"}`), valid: true},
		{name: "successful call"},
		{name: "transport error", input: errors.New("connection closed")},
		{name: "missing code", input: errors.New(`{"errmsg":"denied","trans_id":"fixture"}`)},
		{name: "zero code", input: errors.New(`{"errcode":0,"errmsg":"denied","trans_id":"fixture"}`)},
		{name: "missing message", input: errors.New(`{"errcode":7,"trans_id":"fixture"}`)},
		{name: "missing trace ID", input: errors.New(`{"errcode":7,"errmsg":"denied"}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := expectServerError(tc.input); (err == nil) != tc.valid {
				t.Fatalf("expectServerError(%v) = %v, want valid = %t", tc.input, err, tc.valid)
			}
		})
	}
}
