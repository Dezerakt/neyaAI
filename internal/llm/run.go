package llm

import (
	"bufio"
	"context"
	"fmt"
	"os"
)

func (obj *Control) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			reader := bufio.NewReader(os.Stdin)
			fmt.Print("Enter text: ")
			message, _ := reader.ReadString('\n')

			llmResponse, err := obj.bm.Message(ctx, message)
			if err != nil {
				fmt.Println(err)
			}

			err = obj.vm.TextToSpeech(ctx, llmResponse)
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}
