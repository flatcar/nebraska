package syncer

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flatcar/go-omaha/omaha"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flatcar/nebraska/backend/pkg/api/types"
)

func TestSyncer_FailedChannelDoesNotBlockOthers(t *testing.T) {
	var tracks []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := &omaha.Request{}
		if !assert.NoError(t, xml.NewDecoder(r.Body).Decode(req)) || !assert.Len(t, req.Apps, 1) {
			return
		}
		tracks = append(tracks, req.Apps[0].Track)
		_, _ = w.Write([]byte("not an omaha response"))
	}))
	t.Cleanup(server.Close)

	// A closed stop channel skips the pause between channels.
	stopCh := make(chan struct{})
	close(stopCh)

	s := &Syncer{
		flatcarUpdatesURL: server.URL,
		httpClient:        server.Client(),
		stopCh:            stopCh,
		versions: map[channelDescriptor]string{
			{name: "stable", arch: types.ArchAMD64}: "1000.0.0",
			{name: "beta", arch: types.ArchAMD64}:   "1000.0.0",
			{name: "alpha", arch: types.ArchAMD64}:  "1000.0.0",
		},
	}

	err := s.checkForUpdates()

	assert.ElementsMatch(t, []string{"stable", "beta", "alpha"}, tracks)
	require.Error(t, err)
	for _, name := range []string{"stable", "beta", "alpha"} {
		assert.ErrorContains(t, err, "checking channel "+name)
	}
}
