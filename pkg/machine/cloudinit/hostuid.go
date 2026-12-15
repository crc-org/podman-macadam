package cloudinit

import (
	"bytes"
	"fmt"

	"github.com/containers/podman/v5/pkg/machine/vmconfigs"
	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

// cloud-init's "default" users entry, which creates the distribution's default user.
const defaultUserName = "default"

// hostUIDUser returns a users entry giving the guest user the host user's UID.
// The guest user can only access the host user's files if both have the same UID.
// Podman achieves the same with ignition.
func hostUIDUser(mc *vmconfigs.MachineConfig) User {
	uid := mc.HostUser.UID
	return User{Name: mc.SSH.RemoteUsername, UID: &uid}
}

// isCloudConfig reports whether user-data is a cloud-config document, as
// opposed to e.g. a shell script or a MIME archive.
func isCloudConfig(userData []byte) bool {
	return bytes.HasPrefix(bytes.TrimLeft(userData, " \t\r\n"), []byte("#cloud-config"))
}

// hostUIDUserData returns the cloud-config to merge in front of customUserData
// so that the guest user gets the host user's UID.
//
// cloud-init merges users entries with the same name, and the earlier entry wins
// on conflicting keys. So only the uid is enforced; everything else about the
// user comes from customUserData.
//
// A users list replaces the users list from cloud.cfg, which by default creates
// the distribution's default user. If customUserData has no users key, the
// default entry is added so that the default user is still created.
func hostUIDUserData(mc *vmconfigs.MachineConfig, customUserData []byte) (*UserData, error) {
	doc := map[string]any{}
	if err := yaml.Unmarshal(customUserData, &doc); err != nil {
		return nil, fmt.Errorf("failed to parse custom user-data: %w", err)
	}

	users := []User{hostUIDUser(mc)}
	if _, ok := doc["users"]; !ok {
		users = append([]User{{Name: defaultUserName}}, users...)
	}
	return &UserData{Users: users}, nil
}

// mergeHostUIDUserData merges customUserData with a cloud-config giving the guest
// user the host user's UID. If customUserData is not a cloud-config, or cannot be
// parsed, it is returned unchanged and a warning is logged.
func mergeHostUIDUserData(mc *vmconfigs.MachineConfig, customUserData []byte) ([]byte, error) {
	if !isCloudConfig(customUserData) {
		logrus.Warnf("custom user-data is not a cloud-config, cannot set the UID of user %q: files in mounted volumes may not be accessible", mc.SSH.RemoteUsername)
		return customUserData, nil
	}

	hostUID, err := hostUIDUserData(mc, customUserData)
	if err != nil {
		logrus.Warnf("cannot set the UID of user %q, files in mounted volumes may not be accessible: %v", mc.SSH.RemoteUsername, err)
		return customUserData, nil
	}

	return hostUID.MarshalMultiPart(customUserData)
}
