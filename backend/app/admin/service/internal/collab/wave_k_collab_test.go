package collab

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
)

func TestCollabHelpers_WaveK(t *testing.T) {
	// ParseAllowedOrigins
	require.Nil(t, ParseAllowedOrigins(""))
	require.Equal(t, []string{"https://a.com", "https://b.com"}, ParseAllowedOrigins("https://a.com, https://b.com , "))

	// pickTranslationContent
	trs := []*contentV1.PostTranslation{
		{LanguageCode: trans.Ptr("en-US"), Content: trans.Ptr("<p>Hello</p>")},
		{LanguageCode: trans.Ptr("zh-CN"), Content: trans.Ptr("<p>你好</p>")},
	}
	require.Equal(t, "<p>你好</p>", pickTranslationContent(trs, "zh-CN"))
	require.Equal(t, "<p>Hello</p>", pickTranslationContent(trs, "en-US"))
	require.Equal(t, "<p>Hello</p>", pickTranslationContent(trs, "fr-FR"))
	require.Equal(t, "", pickTranslationContent(nil, "zh-CN"))

	// sameStringMap
	require.True(t, sameStringMap(nil, nil))
	require.True(t, sameStringMap(map[string]any{"a": "1"}, map[string]any{"a": "1"}))
	require.False(t, sameStringMap(map[string]any{"a": "1"}, map[string]any{"a": "2"}))
	require.False(t, sameStringMap(map[string]any{"a": "1"}, map[string]any{"b": "1"}))
	require.False(t, sameStringMap(map[string]any{"a": "1"}, map[string]any{}))

	// sameMarks
	require.True(t, sameMarks(nil, nil))
	m1 := map[string]any{"bold": map[string]any{}, "link": map[string]any{"href": "https://x.com"}}
	m2 := map[string]any{"bold": map[string]any{}, "link": map[string]any{"href": "https://x.com"}}
	m3 := map[string]any{"italic": map[string]any{}}
	require.True(t, sameMarks(m1, m2))
	require.False(t, sameMarks(m1, m3))
	require.False(t, sameMarks(m1, nil))

	// runsOf & runsToItems
	items := []inlineItem{
		{run: &inlineRun{text: "a", marks: map[string]any{"bold": map[string]any{}}}},
		{run: &inlineRun{text: "b", marks: map[string]any{"italic": map[string]any{}}}},
	}
	runs := runsOf(items)
	require.Len(t, runs, 2)
	back := runsToItems(runs)
	require.Len(t, back, 2)

	// parseRoom
	rt, id, lang, ok := parseRoom("post:42:zh-CN")
	require.True(t, ok)
	require.Equal(t, "post", rt)
	require.Equal(t, int64(42), id)
	require.Equal(t, "zh-CN", lang)

	_, _, _, ok = parseRoom("invalid")
	require.False(t, ok)

	// isKnownBlock
	require.True(t, isKnownBlock("p"))
	require.True(t, isKnownBlock("h1"))
	require.True(t, isKnownBlock("blockquote"))
	require.False(t, isKnownBlock("span"))

	// hasRealContent
	require.False(t, hasRealContent(nil))
	require.True(t, hasRealContent([]inlineItem{{run: &inlineRun{text: "hi"}}}))
}
