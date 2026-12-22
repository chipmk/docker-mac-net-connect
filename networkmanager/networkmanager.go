package networkmanager

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"

	"github.com/moby/moby/api/types/network"
)

type NetworkManager struct {
	DockerNetworks map[string]network.Network
}

func New() NetworkManager {
	return NetworkManager{
		DockerNetworks: map[string]network.Network{},
	}
}

// SetInterfaceAddress Set the point-to-point IP address configuration on a network interface.
func (manager *NetworkManager) SetInterfaceAddress(ip string, peerIp string, iface string) (string, string, error) {

	cmd := exec.Command("ifconfig", iface, "inet", ip+"/32", peerIp)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	return stdout.String(), stderr.String(), err
}

// AddRoute Add a route to the macOS routing table.
func (manager *NetworkManager) AddRoute(net string, iface string) (string, string, error) {

	cmd := exec.Command("route", "-q", "-n", "add", "-inet", net, "-interface", iface)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	return stdout.String(), stderr.String(), err
}

// DeleteRoute Delete a route from the macOS routing table.
func (manager *NetworkManager) DeleteRoute(net string) (string, string, error) {

	cmd := exec.Command("route", "-q", "-n", "delete", "-inet", net)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	return stdout.String(), stderr.String(), err
}

func (manager *NetworkManager) ProcessDockerNetworkCreate(network network.Network, iface string) {
	manager.DockerNetworks[network.ID] = network

	for _, config := range network.IPAM.Config {
		if network.Scope == "local" {
			subnet := config.Subnet.String()
			fmt.Printf("Adding route for %s -> %s (%s)\n", subnet, iface, network.Name)

			_, stderr, err := manager.AddRoute(subnet, iface)

			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to add route: %v. %v\n", err, stderr)
			}
		}
	}
}

func (manager *NetworkManager) ProcessDockerNetworkDestroy(network network.Network) {
	for _, config := range network.IPAM.Config {
		if network.Scope == "local" {
			subnet := config.Subnet.String()
			fmt.Printf("Deleting route for %s (%s)\n", subnet, network.Name)

			_, stderr, err := manager.DeleteRoute(subnet)

			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to delete route: %v. %v\n", err, stderr)
			}
		}
	}
	delete(manager.DockerNetworks, network.ID)
}
