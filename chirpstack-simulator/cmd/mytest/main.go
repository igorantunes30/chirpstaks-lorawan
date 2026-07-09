package main

import (
	"context"
	"encoding/hex"
	"sync"
	"time"

	"github.com/brocaar/chirpstack-simulator/simulator"
	"github.com/brocaar/lorawan"
	"github.com/chirpstack/chirpstack/api/go/v4/gw"
	log "github.com/sirupsen/logrus"
)

func mustEUI64(s string) lorawan.EUI64 {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 8 {
		panic("invalid EUI64: " + s)
	}
	var e lorawan.EUI64
	copy(e[:], b)
	return e
}

func mustAES128Key(s string) lorawan.AES128Key {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 16 {
		panic("invalid AES128Key: " + s)
	}
	var k lorawan.AES128Key
	copy(k[:], b)
	return k
}

func main() {
	gatewayID := mustEUI64("0016c001f136bd83")
	devEUI := mustEUI64("8b1dd6bad39496fc")
	appKey := mustAES128Key("f1a00f75d3fe791d3b0b277eb199157d")

	var wg sync.WaitGroup
	ctx := context.Background()

	sgw, err := simulator.NewGateway(
		simulator.WithMQTTCredentials("tcp://localhost:1883", "", ""),
		simulator.WithGatewayID(gatewayID),
		simulator.WithEventTopicTemplate("au915_1/gateway/{{ .GatewayID }}/event/{{ .Event }}"),
		simulator.WithCommandTopicTemplate("au915_1/gateway/{{ .GatewayID }}/command/{{ .Command }}"),
	)
	if err != nil {
		panic(err)
	}

	_, err = simulator.NewDevice(ctx, &wg,
		simulator.WithDevEUI(devEUI),
		simulator.WithAppKey(appKey),
		simulator.WithRandomDevNonce(),
		simulator.WithUplinkInterval(30*time.Second),
		simulator.WithUplinkCount(0),
		simulator.WithUplinkPayload(false, 10, []byte{1, 2, 3, 4}),
		simulator.WithUplinkTXInfo(gw.UplinkTxInfo{
			Frequency: 917200000,
			Modulation: &gw.Modulation{
				Parameters: &gw.Modulation_Lora{
					Lora: &gw.LoraModulationInfo{
						Bandwidth:       125000,
						SpreadingFactor: 7,
						CodeRate:        gw.CodeRate_CR_4_5,
					},
				},
			},
		}),
		simulator.WithGateways([]*simulator.Gateway{sgw}),
		simulator.WithDownlinkHandlerFunc(func(conf, ack bool, fCntDown uint32, fPort uint8, data []byte) error {
			log.WithFields(log.Fields{
				"ack":       ack,
				"fcnt_down": fCntDown,
				"f_port":    fPort,
				"data":      hex.EncodeToString(data),
			}).Info("downlink received")
			return nil
		}),
	)
	if err != nil {
		panic(err)
	}

	wg.Wait()
	log.Info("simulation finished")
}
