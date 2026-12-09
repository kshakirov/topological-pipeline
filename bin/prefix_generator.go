package main

import (
	"fmt"
	"log"
	"net"
	"slices"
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
	pending:=make(map[uuid.UUID]bool,0)
	

	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", p.coordinatorAddress, p.port))
	ackChan := make(chan []uuid.UUID)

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
	go recieveGlobalAck(conn,ackChan)
	var conditionalChan chan Message
	for {
		if len(pending) >= p.Config.pending {
			conditionalChan = nil 
		}else{
			conditionalChan = p.TupleChan
		}
		select {
		case acked_uuids := <-ackChan:
			//		acked_uuids, _ := recieveGlobalAck(conn, ackChan) //tails will be returned back if needed
			for _, uuid := range acked_uuids {

				if ok, _ := pending[uuid]; ok {
					Debug("Acked Globally uuid: ", uuid  )
					delete(pending, uuid)
				}
			}
		case msg:= <-  conditionalChan: 
			//	for msg := range p.TupleChan {
			if msg.RootId != uuid.Nil{

				beginMsg := Begin(msg.RootId, msg.MessageId, 1, 1)
				
				_, err := conn.Write(PrefixFrame(beginMsg))
				if err != nil {
					Debug("PrefixGenerator: cannot write begin ack")
				}
				pending[msg.RootId] = true;
				_, err = conn.Write(PrefixFrame(Encoder(msg)))
				if err != nil {
					Debug("PrefixGenerator: cannot write payload", "value", msg)
				}
				if err !=nil {
					Debug("Can't read ack data")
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
}


func recieveGlobalAck(conn net.Conn, ackChan chan []uuid.UUID)  {
	var tail []byte
	for {
	dataBuffer := make([]byte, 1024)

		//	tail = nil
	uuids := make([]uuid.UUID, 0)
	for {
		rb, err := conn.Read(dataBuffer)
		if err != nil {
			Debug("NodeAgent: Can't read message from Coordinator ", "err", err.Error())
			break
		}
		var frames [][]byte
		var new_tail []byte

		if tail != nil {
			frames, new_tail = Framer(slices.Concat(tail, dataBuffer[0:rb]))
		} else {
			frames, new_tail = Framer(dataBuffer[0:rb])
		}

		if frames != nil {
			for _, frame := range frames {
				if frame[0] == 9 {
					uuid,err := uuid.FromBytes(frame[1:17])
					if err != nil {
						break;
					}
					uuids = append(uuids, uuid)
				}
			}

			
		}
		if new_tail != nil {
			tail = make([]byte, len(new_tail))
			copy(tail, new_tail)
		} else {
			tail = nil
		}
		if len(uuids) > 0 {
			break
		}
	}
		ackChan <- uuids
	}
	//return uuids, tail //for future return 
}
