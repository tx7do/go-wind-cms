package collab

import (
	"context"
	"testing"

	"github.com/reearth/ygo/crdt"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
)

type fakeCollabStateCli struct{ contentV1.CollabDocStateServiceClient }

func (f *fakeCollabStateCli) GetDocState(_ context.Context, _ *contentV1.GetCollabDocStateRequest, _ ...grpc.CallOption) (*contentV1.CollabDocState, error) {
	return &contentV1.CollabDocState{DocUpdate: []byte{1, 2, 3}}, nil
}
func (f *fakeCollabStateCli) StoreDocState(_ context.Context, _ *contentV1.StoreCollabDocStateRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestCollabSeedAndPersistence_Phase55(t *testing.T) {
	// Rich HTML hitting insertBlockNode, insertIntoContainer, insertCodeBlock, collectInline
	html := `
		<p>Hello <strong>bold</strong> <em>italic</em> <a href="https://example.com">link</a> <code>inline</code><br>next</p>
		<h2>Heading Two</h2>
		<blockquote><p>Quoted text</p></blockquote>
		<ul><li>Item One</li><li><p>Item Two</p></li></ul>
		<ol><li>First</li></ol>
		<pre><code class="language-go">fmt.Println("hi")</code></pre>
		<hr>
		<img src="https://example.com/a.png" alt="alt">
		<div><span>Wrapped text</span></div>
	`
	doc := crdt.New()
	require.NoError(t, seedDocFromHTML(doc, html))
	frag := doc.GetXmlFragment("default")
	require.Greater(t, frag.Len(), 0)

	// Empty HTML is a no-op
	require.NoError(t, seedDocFromHTML(crdt.New(), "   "))

	// Persistence wrapper
	p := newGRPCPersistence(&fakeCollabStateCli{})
	state, err := p.LoadDoc("post:1:en")
	require.NoError(t, err)
	require.Equal(t, []byte{1, 2, 3}, state)
	require.NoError(t, p.StoreUpdate("post:1:en", []byte{4, 5}))
}
