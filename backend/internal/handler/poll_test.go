package handler

import (
	"strings"
	"testing"
	"time"
)

func TestBuildPollValidation(t *testing.T) {
	cases := []struct {
		name    string
		req     pollCreateReq
		wantErr string // 期望的错误消息片段；空串表示应通过
	}{
		{"正常单选", pollCreateReq{Question: "晚饭吃什么", Options: []string{"火锅", "烧烤"}}, ""},
		{"正常多选带期限", pollCreateReq{Options: []string{"A", "B", "C"}, MaxChoices: 2, DurationDays: 7}, ""},
		{"选项自动去空白", pollCreateReq{Options: []string{" 火锅 ", "", "烧烤", "  "}}, ""},
		{"仅一个有效选项", pollCreateReq{Options: []string{"唯一", " ", ""}}, "至少需要 2 个选项"},
		{"选项重复", pollCreateReq{Options: []string{"火锅", " 火锅 "}}, "不能重复"},
		{"选项过多", pollCreateReq{Options: manyOptions(21)}, "最多 20 个"},
		{"选项过长", pollCreateReq{Options: []string{strings.Repeat("长", 101), "B"}}, "最多 100 字"},
		{"主题过长", pollCreateReq{Question: strings.Repeat("题", 201), Options: []string{"A", "B"}}, "最多 200 字"},
		{"可选数超过选项数", pollCreateReq{Options: []string{"A", "B"}, MaxChoices: 3}, "不能超过选项数"},
		{"期限为负", pollCreateReq{Options: []string{"A", "B"}, DurationDays: -1}, "0-365"},
		{"期限过长", pollCreateReq{Options: []string{"A", "B"}, DurationDays: 366}, "0-365"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			poll, msg := buildPoll(&tc.req)
			if tc.wantErr == "" {
				if msg != "" {
					t.Fatalf("期望通过，实际返回错误: %s", msg)
				}
				if poll == nil {
					t.Fatal("通过时应返回投票模型")
				}
				return
			}
			if msg == "" || !strings.Contains(msg, tc.wantErr) {
				t.Fatalf("期望错误包含 %q，实际 %q", tc.wantErr, msg)
			}
		})
	}
}

func TestBuildPollDefaults(t *testing.T) {
	poll, msg := buildPoll(&pollCreateReq{Options: []string{" 甲 ", "乙", "丙"}})
	if msg != "" {
		t.Fatalf("构造失败: %s", msg)
	}
	if poll.MaxChoices != 1 {
		t.Errorf("MaxChoices 默认应为 1，实际 %d", poll.MaxChoices)
	}
	if poll.EndsAt != nil {
		t.Error("DurationDays=0 时应长期有效（EndsAt 为空）")
	}
	if len(poll.Options) != 3 {
		t.Fatalf("选项数应为 3，实际 %d", len(poll.Options))
	}
	if poll.Options[0].Label != "甲" {
		t.Errorf("选项应去除首尾空白，实际 %q", poll.Options[0].Label)
	}
	for i, o := range poll.Options {
		if o.Position != i {
			t.Errorf("选项 %d 的 Position 应为 %d，实际 %d", i, i, o.Position)
		}
	}
}

func TestBuildPollDeadline(t *testing.T) {
	poll, msg := buildPoll(&pollCreateReq{Options: []string{"A", "B"}, DurationDays: 7})
	if msg != "" {
		t.Fatalf("构造失败: %s", msg)
	}
	if poll.EndsAt == nil {
		t.Fatal("DurationDays=7 应设置截止时间")
	}
	want := time.Now().Add(7 * 24 * time.Hour)
	if diff := poll.EndsAt.Sub(want); diff < -time.Minute || diff > time.Minute {
		t.Errorf("截止时间偏差过大: %v", diff)
	}
	if poll.IsEnded() {
		t.Error("未来截止的投票不应判定为已截止")
	}
	past := time.Now().Add(-time.Hour)
	poll.EndsAt = &past
	if !poll.IsEnded() {
		t.Error("过去截止的投票应判定为已截止")
	}
}

func manyOptions(n int) []string {
	opts := make([]string, n)
	for i := range opts {
		opts[i] = "选项" + strings.Repeat("x", i+1)
	}
	return opts
}
