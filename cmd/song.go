package cmd

import (
	"github.com/spf13/cobra"
)

var songCmd = &cobra.Command{
	Use:   "song <source> <id>",
	Short: "Look a track up by ID (title, artist, album, artwork)",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		song, err := registry().GetSong(args[0], args[1])
		if err != nil {
			writeError(err.Error())
		}
		writeJSON(song)
	},
}
