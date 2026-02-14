package main

import (
	"fmt"
	"log"

	"github.com/google/gopacket"
	"github.com/google/gopacket/pcap"
)

func listenPort80Traffic() error {

	var (

		iface = "enp0s5"
		snaplen = int32(1600)
		promisc = false
		timeout = pcap.BlockForever
		filter = "tcp and port 80"
		devFound = false
	)

	devices, err := pcap.FindAllDevs()

	if err != nil {
		log.Panicln(err)
	}

	for _, device := range devices {

		if device.Name == iface {

			devFound = true
		}
	}
	if !devFound {

		log.Panicf("device name '%s' does not exist\n", iface)
	}

	handle, err := pcap.OpenLive(iface, snaplen, promisc, timeout)
	if err != nil {

		log.Panicln(err)

	}

	defer handle.Close()

	if err := handle.SetBPFFilter(filter); err != nil {

		log.Panicln(err)
	}

	source := gopacket.NewPacketSource(handle, handle.LinkType())

	for packet := range source.Packets() {

		fmt.Println(packet)
	}

	return nil
}


func listNetworkDevices() error {
	devices, err := pcap.FindAllDevs()
	if err != nil {
		return err
	}

	for _, device := range devices {
		fmt.Println(device.Name)

		for _, address := range device.Addresses {
			fmt.Printf(" IP: %s\n", address.IP)
			fmt.Printf(" Netmask: %s\n", address.Netmask)
		}
	}

	return nil
}


func main() {


if err := listenPort80Traffic(); err != nil {
	log.Panicln(err)
}


	
}
