package drive

import (
	"os"

	"github.com/joho/godotenv"
)

func GetDriveAPIKey() string {
	godotenv.Load()
	key := os.Getenv("GDRIVE_API_KEY")
	return key
}
