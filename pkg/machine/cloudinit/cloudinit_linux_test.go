//go:build !windows && !darwin

package cloudinit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/containers/podman/v5/pkg/machine/define"
	"github.com/containers/podman/v5/pkg/machine/vmconfigs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSSHKey = "ssh-ed25519 AAAA test"

func linuxTestMachineConfig(t *testing.T, mounts bool, customUserData string) *vmconfigs.MachineConfig {
	t.Helper()
	dir := t.TempDir()

	mc := testMachineConfig()
	mc.SSH.IdentityPath = filepath.Join(dir, "id_ed25519")
	require.NoError(t, os.WriteFile(mc.SSH.IdentityPath, []byte("private"), 0o600))
	require.NoError(t, os.WriteFile(mc.SSH.IdentityPath+".pub", []byte(testSSHKey+"\n"), 0o600))

	if mounts {
		mc.Mounts = []*vmconfigs.Mount{{Source: "/home/user", Target: "/home/user", Tag: "vol0"}}
	}

	if customUserData != "" {
		path := filepath.Join(dir, "user-data")
		require.NoError(t, os.WriteFile(path, []byte(customUserData), 0o600))
		userDataFile, err := define.NewMachineFile(path, nil)
		require.NoError(t, err)
		mc.CloudInitConfig.UserData = userDataFile
	}
	return mc
}

func TestGenerateDefaultUserData(t *testing.T) {
	tests := []struct {
		name        string
		mounts      bool
		expectedUID any
	}{
		{name: "host UID with mounts", mounts: true, expectedUID: testHostUID},
		{name: "no UID without mounts", mounts: false, expectedUID: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userData, err := generateUserData(linuxTestMachineConfig(t, tt.mounts, ""))
			require.NoError(t, err)

			users := parseUsers(t, userData)
			require.Len(t, users, 1)
			assert.Equal(t, "core", users[0]["name"])
			assert.Equal(t, tt.expectedUID, users[0]["uid"])
			assert.Equal(t, []any{testSSHKey}, users[0]["ssh_authorized_keys"])
		})
	}
}

func TestGenerateCustomUserData(t *testing.T) {
	customUserData := "#cloud-config\nusers:\n  - name: core\n"

	t.Run("merged with mounts", func(t *testing.T) {
		userData, err := generateUserData(linuxTestMachineConfig(t, true, customUserData))
		require.NoError(t, err)

		parts := parseMultiPart(t, userData)
		require.Len(t, parts, 2)
		assert.Equal(t, []map[string]any{{"name": "core", "uid": testHostUID}}, parseUsers(t, parts[0]))
		assert.Equal(t, customUserData, string(parts[1]))
	})

	t.Run("unchanged without mounts", func(t *testing.T) {
		userData, err := generateUserData(linuxTestMachineConfig(t, false, customUserData))
		require.NoError(t, err)
		assert.Equal(t, customUserData, string(userData))
	})
}
