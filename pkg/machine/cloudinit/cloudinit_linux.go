//go:build !windows && !darwin

package cloudinit

import (
	"github.com/containers/podman/v5/pkg/machine/vmconfigs"
)

func generateDefaultUserData(mc *vmconfigs.MachineConfig) ([]byte, error) {
	userData, err := defaultUserData(mc)
	if err != nil {
		return nil, err
	}

	// virtiofs mounts keep host file ownership, give the user the host UID
	// so that it can access them
	if len(mc.Mounts) > 0 {
		userData.Users[0].UID = hostUIDUser(mc).UID
	}

	return userData.Marshal()
}

func generateUserData(mc *vmconfigs.MachineConfig) ([]byte, error) {
	// If user has not provided any custom user-data, generate default
	// otherwise use the provided one
	if mc.CloudInitConfig.UserData == nil {
		return generateDefaultUserData(mc)
	}

	customUserData, err := mc.CloudInitConfig.UserData.Read()
	if err != nil {
		return nil, err
	}

	// if there are no mounts, the user's UID does not matter, return it as-is
	if len(mc.Mounts) == 0 {
		return customUserData, nil
	}

	// otherwise merge the custom user-data with the user's host UID
	return mergeHostUIDUserData(mc, customUserData)
}

func GetEmbeddedResources(_ *vmconfigs.MachineConfig) []EmbeddedResource {
	return nil
}
