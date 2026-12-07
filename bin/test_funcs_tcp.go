package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net"
	"time"
	"slices"
	"github.com/google/uuid"

)

func testPrefixGeneratorLoopTCP(coordinatorAddress string, port int) func() {
	return func() {

		registrationData := []byte{
			0x53, 0x54, // "ST"
			0x00, 0x05, // payload length = 5
			0x01,       // REGISTER
			0x00, 0x01, // TopologyID = 1
			0x00, 0x01, // NodeID = 3
		}

		coordinator_data := make([]byte, 1024)
	

		conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", coordinatorAddress, port))

		if err != nil {

			Debug("PrefixGenerator: Can't open the connection to Coordinator  ", "hostname", coordinatorAddress, "port", port)
			log.Fatal("Quittig ..")
		}

		wb, err := conn.Write(registrationData) //write can be in batches
		if err != nil {
			Debug("Cannot Write to Coordinator ", "address", coordinatorAddress)
		}
		rb, err := conn.Read(coordinator_data) //read can be in batches

		if err != nil {

			Debug("Cannot Read From Coordinator ")
		}
		_ = wb
		_ = rb

		for {
			value := rand.IntN(256)
			interval := rand.NormFloat64()*0.5 + 2
			duration := time.Duration(interval * float64(time.Second))
			time.Sleep(duration)
			rootID := uuid.New()
			//topology id and node id are hardcoded
			msg := Message{RootId: rootID, ParentId: uuid.Nil, MessageId: rootID, Flags: 0}
			beginMsg := Begin(rootID, rootID, 1, 1)

			_, err := conn.Write(PrefixFrame(beginMsg))
			if err != nil {
				Debug("PrefixGenerator: cannot write begin ack")
			}
			msg.Payload = []byte{byte(value)}
			_, err = conn.Write(PrefixFrame(Encoder(msg)))
			if err != nil {
				Debug("PrefixGenerator: cannot write byte", "value", value)
			}
			acked_uuids, _ := recieve_global_ack(conn) //tails will be returned back if needed
			for _, uuid := range acked_uuids {
				if rootID == uuid {
					Debug("Acked Globally uuid: ", uuid  )
					break;
				}
			}
			if err !=nil {
				Debug("Can't read ack data")
			}
			
			
			// here in future must read the response of coordinator to trottle or slowdonw
			Debug("PrefixGenerator: emitted payload", "duration", duration, "value", value)
		}
	}
}


func recieve_global_ack(conn net.Conn) ([]uuid.UUID, []byte) {

	dataBuffer := make([]byte, 1024)
	var tail []byte
	tail = nil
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
	return uuids, tail //for future return 
}


func handleConnection(conn net.Conn) {
	buf := make([]byte, 64)
	for {
		n, err := conn.Read(buf)
		if n > 0 {
			Debug("Sink: read  bytes from the connection ", "n", n, "byte", buf[0])

		} else if err != nil {
			Debug(" Sink: Can't read from connection")
			return
		}
	}

}

func sendComplete(conn net.Conn,  comleteMsg CompleteMessage){

		m := PrefixFrame(Complete(comleteMsg))
		m_len := len(m)
		for {
			wb, err := conn.Write(m)
			if err != nil {
				Debug("Cannot Write Complete Msg to Coordinator ")
				return
			}
			m_len -= wb
			if m_len <= 0{
				break
			}else{
				m = m[wb:]
			}
			

	}
}
func testSinkGeneratorLoopTCP(coordinatorAddress string, port int) func() {

	return func() {
		registrationData := []byte{
			0x53, 0x54, // "ST"
			0x00, 0x05, // payload length = 5
			0x01,       // REGISTER
			0x00, 0x01, // TopologyID = 1
			0x00, 0x03, // NodeID = 3
		}
		registered := []byte{
			0x53, 0x54, // "ST"
			0x00, 0x01, // payload length = 1
			0x02, // REGISTERED
		}
		coordinatorData := make([]byte, len(registered))

		conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", coordinatorAddress, port))

		if err != nil {
			Debug("Sink: Can't open the connection to Coordinator  ", "hostname", coordinatorAddress, "port", port)
			log.Fatal("Quitting ..")
		}
		defer conn.Close()

		wb, err := conn.Write(registrationData)
		if err != nil {
			Debug("Cannot Write to Coordinator ", "address", coordinatorAddress)
			return
		}
		_ = wb

		rb, err := io.ReadFull(conn, coordinatorData)
		if err != nil {
			Debug("Cannot Read From Coordinator ", "error", err)
			return
		}
		_ = rb
		if !bytes.Equal(coordinatorData, registered) {
			Debug("Sink: unexpected registration response", "data", coordinatorData)
			return
		}
		Debug("Sink: registered in Coordinator", "topology_id", 1, "node_id", 3)

		//		handleConnection(conn)
		messages := make(chan Message)
		go recieve_loop(conn, messages)

		for msg := range messages {
			completeMsg:= CompleteMessage{RootId:msg.RootId, CompletedId: msg.MessageId}

			sendComplete(conn, completeMsg)
			Debug("Sink received Message",
				"root", msg.RootId,
				"message", msg.MessageId,
				"payload", msg.Payload,
			)
		}
		

	}
}


func testPrefixRuntimeFuncTCP() func(messageChan chan Message) {
	return func(messageChan chan Message) {


		for {
			value := rand.IntN(256)
			interval := rand.NormFloat64()*0.5 + 2
			duration := time.Duration(interval * float64(time.Second))
			time.Sleep(duration)
			rootID := uuid.New()
			//topology id and node id are hardcoded
			msg := Message{RootId: rootID, ParentId: uuid.Nil, MessageId: rootID, Flags: 0}



			msg.Payload = []byte{byte(value)}
			messageChan <- msg 

			Debug("PrefixGenerator: emitted messge", "duration", duration, "value", value)
		}
	}
}
