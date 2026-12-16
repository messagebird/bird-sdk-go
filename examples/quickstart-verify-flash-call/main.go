package main

import (
	"context"
	"fmt"
	"log"
	"os"

	bird "github.com/messagebird/bird-sdk-go"
	"github.com/messagebird/bird-sdk-go/option"
)

func main() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	phone := os.Getenv("BIRD_FLASH_PHONE")
	if phone == "" {
		log.Fatal("Set BIRD_FLASH_PHONE to a number you control.")
	}
	ctx := context.Background()
	to := bird.FlashCallTo{PhoneNumber: phone}
	if code := os.Getenv("BIRD_FLASH_CODE"); code != "" {
		result, err := client.Verify.FlashCalls.Check(ctx, bird.VerifyFlashCallsCheckParams{To: to, Code: code})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(*result.Success, result.Reason)
		return
	}
	settings, err := client.Verify.FlashCalls.Settings.Get(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(settings.Enabled, settings.Countries, settings.SpendLimit)
	if !settings.Enabled {
		log.Fatal("Ask Bird to enable Flash Call for this organization.")
	}
	idempotencyKey := os.Getenv("BIRD_FLASH_IDEMPOTENCY_KEY")
	if idempotencyKey == "" {
		log.Fatal("Set BIRD_FLASH_IDEMPOTENCY_KEY to a unique key for this call and retain it for retries.")
	}
	// Save the first request time with the key. Retry only within three hours
	// of that first request. Later retries or lost responses do not restart
	// the window. An expired key can place another billable call.
	// After the deadline, reconcile by recipient and creation time before creating again.
	verification, err := client.Verify.FlashCalls.Create(ctx, bird.VerifyFlashCallsCreateParams{To: to}, option.WithIdempotencyKey(idempotencyKey))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(verification.Id, verification.FlashCall)
	// Save the ID to recover status after a lost check response. Run again with
	// BIRD_FLASH_CODE set to the caller number or suffix, preserving leading zeroes.
}
