package cloudinit

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"testing"

	"github.com/containers/podman/v5/pkg/machine/vmconfigs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const testHostUID = 21684

func testMachineConfig() *vmconfigs.MachineConfig {
	return &vmconfigs.MachineConfig{
		HostUser: vmconfigs.HostUser{UID: testHostUID},
		SSH:      vmconfigs.SSHConfig{RemoteUsername: "core"},
	}
}

// parseUsers returns the users list of a cloud-config document.
func parseUsers(t *testing.T, cloudConfig []byte) []map[string]any {
	t.Helper()
	var doc struct {
		Users []map[string]any `yaml:"users"`
	}
	require.NoError(t, yaml.Unmarshal(cloudConfig, &doc))
	return doc.Users
}

// parseMultiPart returns the bodies of the parts of a MIME multi-part archive.
func parseMultiPart(t *testing.T, archive []byte) [][]byte {
	t.Helper()
	msg, err := mail.ReadMessage(bytes.NewReader(archive))
	require.NoError(t, err)
	mediaType, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	require.NoError(t, err)
	require.Equal(t, "multipart/mixed", mediaType)

	var parts [][]byte
	reader := multipart.NewReader(msg.Body, params["boundary"])
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			return parts
		}
		require.NoError(t, err)
		assert.Equal(t, "text/cloud-config", part.Header.Get("Content-Type"))
		body, err := io.ReadAll(part)
		require.NoError(t, err)
		parts = append(parts, body)
	}
}

func TestHostUIDUserData(t *testing.T) {
	tests := []struct {
		name          string
		userData      string
		expectedUsers []map[string]any
	}{
		{
			name:     "custom users are kept",
			userData: "#cloud-config\nusers:\n  - name: core\n    sudo: ALL=(ALL) NOPASSWD:ALL\n",
			expectedUsers: []map[string]any{
				{"name": "core", "uid": testHostUID},
			},
		},
		{
			name:     "empty custom users list is kept",
			userData: "#cloud-config\nusers: []\n",
			expectedUsers: []map[string]any{
				{"name": "core", "uid": testHostUID},
			},
		},
		{
			name:     "default user is kept without custom users",
			userData: "#cloud-config\nruncmd:\n  - echo hello\n",
			expectedUsers: []map[string]any{
				{"name": "default"},
				{"name": "core", "uid": testHostUID},
			},
		},
		{
			name:     "default user is kept with empty custom user-data",
			userData: "#cloud-config\n",
			expectedUsers: []map[string]any{
				{"name": "default"},
				{"name": "core", "uid": testHostUID},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userData, err := hostUIDUserData(testMachineConfig(), []byte(tt.userData))
			require.NoError(t, err)

			// check the marshalled form: entries must only carry the fields
			// they set, or they would override the custom user-data
			marshalled, err := userData.Marshal()
			require.NoError(t, err)
			assert.Equal(t, tt.expectedUsers, parseUsers(t, marshalled))
		})
	}
}

func TestMergeHostUIDUserData(t *testing.T) {
	customUserData := []byte("#cloud-config\nusers:\n  - name: core\n    ssh_authorized_keys:\n      - ssh-ed25519 AAAA\n")

	merged, err := mergeHostUIDUserData(testMachineConfig(), customUserData)
	require.NoError(t, err)

	parts := parseMultiPart(t, merged)
	require.Len(t, parts, 2)
	// the host UID part must come first so that its uid wins
	assert.Equal(t, []map[string]any{{"name": "core", "uid": testHostUID}}, parseUsers(t, parts[0]))
	assert.Equal(t, customUserData, parts[1])
}

func TestMergeHostUIDUserDataUnchanged(t *testing.T) {
	tests := []struct {
		name     string
		userData string
	}{
		{
			name:     "shell script",
			userData: "#!/bin/sh\necho hello\n",
		},
		{
			name:     "invalid cloud-config",
			userData: "#cloud-config\nruncmd: [\n",
		},
		{
			// accepted by cloud-init, rejected by yaml.v3
			name:     "duplicate keys",
			userData: "#cloud-config\nruncmd:\n  - echo a\nruncmd:\n  - echo b\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged, err := mergeHostUIDUserData(testMachineConfig(), []byte(tt.userData))
			require.NoError(t, err)
			assert.Equal(t, tt.userData, string(merged))
		})
	}
}

func TestIsCloudConfig(t *testing.T) {
	assert.True(t, isCloudConfig([]byte("#cloud-config\n")))
	assert.True(t, isCloudConfig([]byte("\n  #cloud-config\nusers: []\n")))
	assert.False(t, isCloudConfig([]byte("#!/bin/sh\n")))
	assert.False(t, isCloudConfig([]byte("Content-Type: multipart/mixed; boundary=x\n")))
	assert.False(t, isCloudConfig(nil))
}
