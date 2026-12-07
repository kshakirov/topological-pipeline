package main

import (
	"fmt"
	"log"
	"net"

	"github.com/google/uuid"
)

func (p * PrefixGeneratorTCP2) GeneratorRuntime(){
	registrationData := []byte{
		0x53, 0x54, // "ST"
		0x00, 0x05, // payload length = 5
		0x01,       // REGISTER
		0x00, 0x01, // TopologyID = 1
		0x00, 0x01, // NodeID = 3
	}

	coordinator_data := make([]byte, 1024)
	

	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", p.coordinatorAddress, p.port))

	if err != nil {

		Debug("PrefixGenerator: Can't open the connection to Coordinator  ", "hostname", p.coordinatorAddress, "port", p.port)
		log.Fatal("Quittig ..")
	}

	wb, err := conn.Write(registrationData) //write can be in batches
	if err != nil {
		Debug("Cannot Write to Coordinator ", "address", p.coordinatorAddress)
	}
	rb, err := conn.Read(coordinator_data) //read can be in batches

	if err != nil {

		Debug("Cannot Read From Coordinator ")
	}
	_ = wb
	_ = rb

	for msg := range p.TupleChan {
		if msg.RootId != uuid.Nil{
			beginMsg := Begin(msg.RootId, msg.MessageId, 1, 1)
			
			_, err := conn.Write(PrefixFrame(beginMsg))
			if err != nil {
				Debug("PrefixGenerator: cannot write begin ack")
			}
			_, err = conn.Write(PrefixFrame(Encoder(msg)))
			if err != nil {
				Debug("PrefixGenerator: cannot write payload", "value", msg)
			}
			if err !=nil {
				Debug("Can't read ack data")
			}
			acked_uuids, _ := recieve_global_ack(conn) //tails will be returned back if needed
			for _, uuid := range acked_uuids {
				if msg.RootId == uuid {
					Debug("Acked Globally uuid: ", uuid  )
					break;
				}
			}

		}else {
		
			_, err = conn.Write(PrefixFrame(Encoder(msg)))
			if err != nil {
				Debug("PrefixGenerator: cannot write payload", "value", msg)
			}
			if err !=nil {
				Debug("Can't read ack data")
			}
		}
		
		// here in future must read the response of coordinator to trottle or slowdonw
		Debug("PrefixGenerator: emitted payload", "RootId", msg.RootId, "Payload length",len( msg.Payload))
	}
}


