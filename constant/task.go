package constant

type TaskPlatform string

const (
	TaskPlatformSuno       TaskPlatform = "suno"
	TaskPlatformMidjourney              = "mj"
	// TaskPlatformMiniMaxH3 is stored separately from the legacy MiniMax
	// platform so the polling worker can select the OpenAI-compatible H3 API
	// without changing the channel type (35) used for key and billing lookup.
	TaskPlatformMiniMaxH3 TaskPlatform = "minimax-h3"
	// TaskPlatformVideoCTMoai identifies the dedicated CTMOAI video-account
	// integration. It intentionally is not a channel type: credentials and
	// model capabilities live in the video_accounts table.
	TaskPlatformVideoCTMoai TaskPlatform = "ctmoai-video"
)

const (
	TaskActionImageToVideo     = "image_to_video"
	TaskActionTextToVideo      = "text_to_video"
	TaskActionFirstTailToVideo = "first_tail_to_video"
	TaskActionReferenceToVideo = "reference_to_video"
	TaskActionRemix            = "remix"
)

// Deprecated: legacy action names kept for the inline task adaptors, which
// still describe actions with the pre-plugin vocabulary.
const (
	SunoActionMusic  = "MUSIC"
	SunoActionLyrics = "LYRICS"

	TaskActionGenerate          = TaskActionImageToVideo
	TaskActionTextGenerate      = TaskActionTextToVideo
	TaskActionFirstTailGenerate = TaskActionFirstTailToVideo
	TaskActionReferenceGenerate = TaskActionReferenceToVideo
	TaskActionRemixGenerate     = TaskActionRemix
)

var legacyTaskActionAliases = map[string]string{
	"generate":          TaskActionImageToVideo,
	"textGenerate":      TaskActionTextToVideo,
	"firstTailGenerate": TaskActionFirstTailToVideo,
	"referenceGenerate": TaskActionReferenceToVideo,
	"remixGenerate":     TaskActionRemix,
}

// TaskPluginEnabled is the master switch for the whole task-plugin system.
// When disabled, factory and override plugins both stop serving.
var TaskPluginEnabled = true

// NormalizeTaskAction maps persisted legacy action names to the canonical task
// action vocabulary. Unknown platform-specific actions pass through unchanged.
func NormalizeTaskAction(action string) string {
	if canonical, ok := legacyTaskActionAliases[action]; ok {
		return canonical
	}
	return action
}
