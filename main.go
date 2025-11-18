package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"gitlab.com/gomidi/midi/v2"

	"github.com/chriserin/sq/macmididrv"
)

func getMidiMessageType(statusByte byte) string {
	msgType := statusByte & 0xF0
	switch msgType {
	case 0x80:
		return "NoteOff"
	case 0x90:
		return "NoteOn"
	case 0xA0:
		return "PolyAftertouch"
	case 0xB0:
		return "ControlChange"
	case 0xC0:
		return "ProgramChange"
	case 0xD0:
		return "ChannelAftertouch"
	case 0xE0:
		return "PitchBend"
	case 0xF0:
		return "System"
	default:
		return "Unknown"
	}
}

var rootCmd = &cobra.Command{
	Use:   "midi-listener [input-name]",
	Short: "Listen to MIDI messages from a virtual input port",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		inputName := args[0]
		fmt.Println("Opening MIDI input port:", inputName)
		driver, err := macmididrv.New()
		if err != nil {
			fmt.Println("Can't open MIDI driver:", err)
			return
		}
		in, err := driver.OpenVirtualIn(inputName)
		if err != nil {
			fmt.Println("Can't open virtual MIDI input port:", err)
			return
		}
		defer midi.CloseDriver()

		fmt.Println("Listening for MIDI messages. Press Ctrl+C to stop...")

		port := in

		PrintHeader()

		var firstTimestamp int32 = -1

		var resetTime = 20 * time.Second

		timer := time.AfterFunc(resetTime, func() {
			firstTimestamp = -1
			PrintHeader()
		})

		stop, err := midi.ListenTo(port, func(msg midi.Message, timestampms int32) {
			timer.Reset(resetTime)
			bytes := msg.Bytes()
			if firstTimestamp == -1 {
				firstTimestamp = timestampms
			}
			timestampms -= firstTimestamp
			seconds := float64(timestampms) / 1000.0
			fmt.Printf("%-12.3f", seconds)
			if len(bytes) > 0 {
				fmt.Printf(" %-18s", getMidiMessageType(bytes[0]))
				for i := 1; i < len(bytes); i++ {
					fmt.Printf(" %-4d", bytes[i])
				}
			}
			fmt.Println()
		}, midi.UseSysEx())

		if err != nil {
			log.Fatalf("Failed to listen to MIDI port: %v", err)
		}

		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c

		stop()
	},
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func PrintHeader() {
	fmt.Println("")
	fmt.Printf("%-12s %-18s %-4s %-4s\n", "Timestamp(s)", "Type", "B1", "B2")
	fmt.Println("---------------------------------------------------")
}
