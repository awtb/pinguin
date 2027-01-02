package ip

import (
	"fmt"
)

type IPProtocolVer uint8
type ProtocolType uint8
type NextProtocol uint8

const (
	IPV4 IPProtocolVer = 4
	IPV6 IPProtocolVer = 6
)

const (
	ProtocolICMP ProtocolType = 1
	ProtocolTCP  ProtocolType = 6
	ProtocolUDP  ProtocolType = 17
)

const (
	TCP  NextProtocol = 6
	ICMP NextProtocol = 1
	UDP  NextProtocol = 17
)

type Packet struct {
	Version         IPProtocolVer
	IHL             uint8
	DSCP            uint8
	ECN             uint8
	TotalLength     uint16
	Identification  uint16
	Flags           uint8
	FragmentOffset  uint16
	TTL             uint8
	Protocol        ProtocolType
	Checksum        uint16
	SourceAddr      uint32
	DestinationAddr uint32
	Payload         []byte
}

func BuildPacket(
	ttl uint8,
	protocol ProtocolType,
	sourceAddr []byte,
	destinationAddr []byte,
	version IPProtocolVer,
	payload []byte,
) (*Packet, error) {
	if version != IPV4 {
		return nil, fmt.Errorf("Only IPV4 is currently supported.")
	}

	packet := &Packet{
		TTL:             ttl,
		Version:         version,
		Protocol:        protocol,
		Payload:         payload,
		SourceAddr:      sourceAddr,
		DestinationAddr: destinationAddr,
	}

	// packet.checkSum = calculateChecksum(packet)

	// Notes
	// 1. How to calculate checksum? Learn algo from IPV4 spec
	// 2. Maybe a more high-level type for both source & destinations?
	// 3. TotalLength should be private? We calculate it by ourself, by the way.
	// 4. Should we provide machenisms to set other params, such as DSCP / ECN / TTL / Identification?
	// 5. Realated to 4, probably we can do exactly the same with DSCP / ECN / TTL (provide a list of consts as enums)

	return packet, nil
}

func (packet *Packet) Marshal() []byte {
	var data = make([]byte, packet.TotalLength)

	data[0] = byte(packet.Version)<<4 | packet.IHL

	data[1] = packet.DSCP<<6 | packet.ECN

	data[2] = byte(packet.TotalLength >> 8)
	data[3] = byte(packet.TotalLength)

	data[4] = byte(packet.Identification >> 8)
	data[5] = byte(packet.Identification)

	data[6] = packet.Flags<<5 | byte(packet.FragmentOffset>>8)
	data[7] = byte(packet.FragmentOffset)

	data[8] = byte(packet.TTL)

	data[9] = byte(packet.Protocol)

	data[10] = byte(packet.Checksum >> 8)
	data[11] = byte(packet.Checksum)

	data[12] = byte(packet.SourceAddr >> 24)
	data[13] = byte(packet.SourceAddr >> 16)
	data[14] = byte(packet.SourceAddr >> 8)
	data[15] = byte(packet.SourceAddr)

	data[16] = byte(packet.DestinationAddr >> 24)
	data[17] = byte(packet.DestinationAddr >> 16)
	data[18] = byte(packet.DestinationAddr >> 8)
	data[19] = byte(packet.DestinationAddr)

	for i := uint16(packet.IHL) * 4; i < packet.TotalLength; i++ {
		data[i] = packet.Payload[i-uint16(packet.IHL*4)]
	}

	return data
}

func Unmarshal(data []byte) *Packet {
	//TODO(Ilyas): Implement packet validation

	var version = data[0] >> 4
	var ihl = data[0] & 0xF
	var dscp = data[1] >> 2
	var ecn = data[1] & 0b11
	var totalLength = uint16(data[2])<<8 | uint16(data[3])
	var identification = uint16(data[4])<<8 | uint16(data[5])
	var flags = data[6] >> 5
	var fragmentOffset = uint16(data[6]&0b11111)<<8 | uint16(data[7])
	var ttl = data[8]
	var nextProtocol = data[9]
	var headerChecksum = uint16(data[10])<<8 | uint16(data[11])
	var sourceAddress = ((uint32(data[12])<<8|uint32(data[13]))<<8|uint32(data[14]))<<8 | uint32(data[15])
	var destAddress = ((uint32(data[16])<<8|uint32(data[17]))<<8|uint32(data[18]))<<8 | uint32(data[19])

	var payload = data[ihl*4 : totalLength]

	return &Packet{
		Version:         IPProtocolVer(version),
		IHL:             ihl,
		DSCP:            dscp,
		ECN:             ecn,
		TotalLength:     totalLength,
		Identification:  identification,
		Flags:           flags,
		FragmentOffset:  fragmentOffset,
		TTL:             ttl,
		Protocol:        ProtocolType(nextProtocol),
		SourceAddr:      sourceAddress,
		DestinationAddr: destAddress,
		Checksum:        headerChecksum,
		Payload:         payload,
	}
}
