package collab

import (
	"testing"

	"github.com/reearth/ygo/crdt"
	"github.com/stretchr/testify/require"
)

func TestSeedDocFromHTMLContainers_Phase163(t *testing.T) {
	doc := crdt.New()
	htmlInput := `
		<blockquote>
			plain quote text
			<p>nested paragraph</p>
			<ul><li>bullet one</li><li>bullet two</li></ul>
			<ol><li>ordered one</li></ol>
			<div>fallback div inside blockquote</div>
		</blockquote>
		<pre>raw pre without code tag</pre>
		<pre><code class="language-go">fmt.Println("hi")</code></pre>
		<div><p>wrapper child block</p></div>
		<div>inline only wrapper</div>
		<ul><li>parent<ul><li>child ul</li></ul><ol><li>child ol</li></ol></li></ul>
		<p><strong><em>nested marks</em></strong> and <a href="https://example.com">link</a> and <code>inline code</code></p>
	`
	require.NoError(t, seedDocFromHTML(doc, htmlInput))
	frag := doc.GetXmlFragment("default")
	require.Greater(t, frag.Len(), 0)
}
