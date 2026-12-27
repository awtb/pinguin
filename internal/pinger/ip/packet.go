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
	//TODO: Implement me.
	return nil
}

func Unmarshal(data []byte) *Packet {
	//TODO(Ilyas): Implement validation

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
