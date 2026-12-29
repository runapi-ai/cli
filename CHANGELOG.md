# Changelog

## [v0.21.0](https://github.com/runapi-ai/cli/releases/tag/v0.21.0) - 2026-12-29

### Added
- Support Seedance 2.6, Seedance 2.6 Flash, Seedance 2.5 omni_reference_task_type, and the Seedance 2.5 draft creation and final render workflow.


## [v0.20.1](https://github.com/runapi-ai/cli/releases/tag/v0.20.1) - 2026-12-28

### Changed
- Remove creation commands for retired Producer FUZZ, Luma, and Runway Aleph families while preserving historical task polling.


## [v0.20.0](https://github.com/runapi-ai/cli/releases/tag/v0.20.0) - 2026-12-22

### Added
- Use midjourney-v8.2 for standard fast image generation with optional prompt translation and split images.


## [v0.19.0](https://github.com/runapi-ai/cli/releases/tag/v0.19.0) - 2026-12-08

### Added
- Submit bug reports with a stable idempotency key and receive a report reference.
- Add `runapi happywan text-to-video` for HappyWan and HappyWan Prime video generation, editing, and extension.

### Changed
- Restrict Flux Kontext `safety_tolerance` to integers `0` through `2` (default `2`) across generation and editing.
  Migration: Use an integer from `0` to `2` or omit `safety_tolerance`.

### Removed
- Remove 480p and 580p from Wan Animate Move resolution choices and default to 720p.
  Migration: Use 720p or omit output_resolution for Move. Replace continues to support 480p, 580p, and 720p.
- Remove `spicy` from Grok Imagine video `motion_style` options (`fun` and `normal` remain supported).
  Migration: Use `fun`, `normal`, or omit `motion_style` when calling Grok Imagine video endpoints.
- Remove the retired enable_safety_checker option from generated CLI contract help.
  Migration: Omit enable_safety_checker from requests; the API silently ignores it for existing callers.


## [v0.18.0](https://github.com/runapi-ai/cli/releases/tag/v0.18.0) - 2026-12-01

### Added
- Support nano-banana-2.1 for single-image generation and editing at 1K, 2K, and 4K.
- Add Muse Video text-to-video and image-to-video commands.
- Add GPT Image 2.6 text-to-image and edit-image commands.
- Support the three public Seedream 5.5 model IDs, output resolution and background controls, and layer decomposition image limits and text recognition.
- Add KIE image upscaling with string multipliers and video upscaling with target resolution, task polling, and typed results.
- Add MiniMax H3 text-to-image and image editing with typed image results.
- Support Flash 1.2 generation, reference video editing, reusable characters, and continuation of completed videos with task polling.
- Add Nemotron 3.5 speech-to-text task creation and result retrieval.
- Add Suno Speech generation from a description or an exact script with asynchronous task retrieval.
- Support Seedance 2.5 Flash with frame and audio-only references and explicit reference task types.
- Support Kling 4.0 standard, series, ecommerce, and webpage images with ordered image results.
- Add LTX Video text, image, and audio-to-video generation.
- Expose 4k output resolution for Seedance 2.5, with H.265 (HEVC) 10-bit output.

### Changed
- Add Kling 4.0 keyframe and reference-to-video actions to the generated CLI contract.
- Accept omitted and empty Producer prompt and lyrics values while retaining the instrumental lyrics validation.
- Make the Suno add-samples start_seconds argument optional and default it to 0 seconds.
- Expose Kling V3 Omni image-to-video custom multi-shot fields, conditional prompt validation, and fixed aspect ratios in the generated CLI contract.
- The nano-banana-edit edit_image contract now accepts 1 to 10 source_image_urls, matching the service limit.
- Expose only the Suno V6 model family (`suno-v6`, `suno-v6-mini`, `suno-v6-wild`) in the generated CLI contract and enable `suno-v6` on all Suno music and audio endpoints.
- Withhold unreleased Vidu and Qwen 2.1 callable metadata; constrain unconfirmed Seedance adaptive-duration projections where present.

### Fixed
- Require a nonempty dialogue array whose turns contain text and voice, matching the ElevenLabs text-to-dialogue API contract.
- Upgrade the indirect dependency chain promptui → chzyer/readline → golang.org/x/sys.
- When an async action or wait reaches --timeout, the error message and JSON details now include the task ID, service, action, and a runapi get command to retrieve the result later.


## [v0.17.0](https://github.com/runapi-ai/cli/releases/tag/v0.17.0) - 2026-11-04

### Added
- Support nano-banana-2.1 for single-image generation and editing at 1K, 2K, and 4K.
- Add Muse Video text-to-video and image-to-video commands.

### Changed
- Accept omitted and empty Producer prompt and lyrics values while retaining the instrumental lyrics validation.
- Withhold unreleased Vidu and Qwen 2.1 callable metadata; constrain unconfirmed Seedance adaptive-duration projections where present.

### Fixed
- Require a nonempty dialogue array whose turns contain text and voice, matching the ElevenLabs text-to-dialogue API contract.
- Upgrade the indirect dependency chain promptui → chzyer/readline → golang.org/x/sys.


## [v0.16.0](https://github.com/runapi-ai/cli/releases/tag/v0.16.0) - 2026-10-22

### Breaking
- Fish s1, s2-pro and s2.1-pro temporary cloning accepts at most one HTTPS audio URL with its exact transcript and cannot be combined with voice_id.
  Migration: Upload local or Base64 audio through POST /api/v1/files, pass the returned URL in references[0].audio with exact text, keep one sample and remove voice_id. Ensure the URL remains valid while queued and read. Choose voice_id alone for an existing voice.

### Added
- Add text-to-image and edit-image commands for Qwen 2.1; the content safety toggle is available on text-to-image only.
- Add text-to-video and image-to-video commands for HeyGen Video.
- Add custom and automatic shot_type storyboarding with optional sound and custom shot duration constraints.
- Add Vidu Q4 image-to-video and reference-to-video creation and task retrieval.

### Changed
- Apply gofmt to the Qwen 3 client field without changing CLI behavior.
- Generated CLI contract help lists background transparent for seedream-5-pro-edit, which requires output_format png.
- Generated CLI contract help lists background (transparent, opaque, or auto) for GPT Image 2 and GPT Image 2.5 text-to-image and edit-image.
- The seedance text-to-video command accepts duration_seconds -1 (automatic) in addition to 4-15 for seedance-2.0, seedance-2.0-fast, and seedance-2-mini.
- Show the server defaults for aspect_ratio on Kling 3.0, Kling v2.5 Turbo and Kling v2.1 Master text-to-video (16:9), Seedance 2.0, 2.0 Fast and 2 Mini (16:9), Flux 2 Flex and Pro (1:1) and HappyHorse text-to-video (16:9), generate_audio on Seedance 2.0 and 2.0 Fast (true), output_resolution on OmniHuman 1.5 (1080p), and aspect_ratio (1:1) and output_resolution (2k) on Seedream v4 text-to-image and edit.
- Update help for Grok Imagine, Kling motion control, Seedance 2.5, Seedream, and Wan 2.7 Image parameter limits.
- Declare output_count default 1 for every Ideogram V3 model, matching the image count the service generates when the field is omitted.

### Removed
- Remove retired model choices from creation metadata and document historical task lookup.
  Migration: Retired models return HTTP 410 for new requests. Query existing task IDs with the original task endpoint; no automatic replacement is applied.


## [v0.15.0](https://github.com/runapi-ai/cli/releases/tag/v0.15.0) - 2026-10-08

### Changed
- Send request parameters to the service without local validation. Model ids and parameter values the service supports work without a CLI upgrade; `--help` still lists fields, known models, and documented constraints.
  Migration: Invalid parameters now fail with the service's API error, including its status and message, instead of a local validation error before the request.
- Show the auto server default for audio_setting on happyhorse edit-video in generated CLI contract help.

### Fixed
- Keep Gemini Omni character creation inputs out of accepted-task polling URLs.
  Migration: Long descriptions remain in the creation body; the CLI follows the returned Location to the terminal character response.


## [v0.14.1](https://github.com/runapi-ai/cli/releases/tag/v0.14.1) - 2026-09-29

### Changed
- Mark output_resolution required for Wan 2.5 and Kling 3.0 motion control, audio for Wan 2.6 Flash edit, and duration_seconds for sound effects, add the Kling 2.6 sound-mode and Hailuo 2.3 1080p duration rules, and show server defaults for optional media fields, in generated CLI contract help.
- Generated CLI contract help lists duration_seconds 5 and 10 as the only accepted values for wan-2.5-image-to-video and wan-2.5-text-to-video.


## [v0.14.0](https://github.com/runapi-ai/cli/releases/tag/v0.14.0) - 2026-09-28

### Added
- Add `runapi typesafe system-one` for synchronous TypeSafe Jev structured decisions.

### Changed
- Document remaster_audio's optional variation_category and source constraints, and the Live Responses delegation contract shape, in generated CLI contract help.


## [v0.13.4](https://github.com/runapi-ai/cli/releases/tag/v0.13.4) - 2026-09-16

### Added
- Add Suno V6 model variants to generated CLI contract metadata.
- Add runapi suno personas, voices, style-expansions, timestamped-lyrics, audio-exports, music-visualizations, and music-from-sample commands.
- Notify interactive users when a newer RunAPI CLI version is available.

### Changed
- Refresh generated contract metadata so CLI help and validation include canonical Voice handles.


## [v0.13.3](https://github.com/runapi-ai/cli/releases/tag/v0.13.3) - 2026-09-11

### Added
- Add GPT Image 2.5 text-to-image and image editing commands.


## [v0.13.2](https://github.com/runapi-ai/cli/releases/tag/v0.13.2) - 2026-09-09

### Changed
- Validate Nano Banana Pro requests with no more than eight reference images.

### Fixed
- Reject non-auto aspect ratios for Seedance 2.5 frame-guided video requests before submission.


## [v0.13.1](https://github.com/runapi-ai/cli/releases/tag/v0.13.1) - 2026-09-07

### Added
- Add gemini-omni-flash-1-1 request validation and frame-control help to the Gemini Omni text-to-video command.
- Accept and describe the optional full-body reference image for Gemini Omni character creation.

### Fixed
- Add optional prompt input for Suno add samples requests.


## [v0.13.0](https://github.com/runapi-ai/cli/releases/tag/v0.13.0) - 2026-09-04

### Breaking
- Correct Image 2.0 edit validation to require source_image_urls and aspect_ratio instead of task-based edit fields.
  Migration: Replace source_task_id and mask_indices with one to five source_image_urls and an aspect_ratio; prompt is optional.

### Added
- Add the Grok Imagine segment-map command and Image 2.0 request validation metadata.
- Accept public image_url inputs for Image 2.0 segment-map requests.

### Changed
- Refresh generated contract metadata for hybrid terminal and 202 Task API responses.
- Fish Audio speech and voice creation, Midjourney utility actions, OpenAI-compatible transcription, and OpenAI TTS now automatically resume accepted Tasks and print their terminal responses.
- Add length limits for prompt, lyrics, style, title and range limits for style_weight, weirdness_constraint, audio_weight across Suno endpoints.

### Deprecated
- Deprecate source_task_id for Image 2.0 segment-map requests.
  Replacement: Send image_url instead; source_task_id remains accepted for compatibility.

### Fixed
- Restrict Topaz image upscale commands to the supported 1x, 2x, and 4x factors.


## [v0.12.1](https://github.com/runapi-ai/cli/releases/tag/v0.12.1) - 2026-08-25

### Breaking
- Correct Image 2.0 edit validation to require source_image_urls and aspect_ratio instead of task-based edit fields.
  Migration: Replace source_task_id and mask_indices with one to five source_image_urls and an aspect_ratio; prompt is optional.

### Added
- Add the Grok Imagine segment-map command and Image 2.0 request validation metadata.
- Accept public image_url inputs for Image 2.0 segment-map requests.

### Deprecated
- Deprecate source_task_id for Image 2.0 segment-map requests.
  Replacement: Send image_url instead; source_task_id remains accepted for compatibility.

### Fixed
- Restrict Topaz image upscale commands to the supported 1x, 2x, and 4x factors.


## [v0.12.0](https://github.com/runapi-ai/cli/releases/tag/v0.12.0) - 2026-08-21

### Added
- Add the Grok Imagine segment-map command and Image 2.0 request validation metadata.
- Accept 1080p output resolution for Seedance 2.5 video generation.
- Add Kling text-to-video and edit-video commands with current contract validation.


## [v0.11.0](https://github.com/runapi-ai/cli/releases/tag/v0.11.0) - 2026-08-18

### Added
- Add create-voice, list-voices, and get-voice commands with generated help and validation metadata.
- Accept reusable voice IDs in Fish Audio text-to-speech commands.
- Create, list, retrieve, download, and delete persistent Files, and compose Files from multipart Uploads while preserving the temporary files create command.

### Fixed
- Reject Suno text-to-music auto_lyrics prompts longer than 3000 characters before creating a task.


## [v0.10.2](https://github.com/runapi-ai/cli/releases/tag/v0.10.2) - 2026-08-14

### Fixed
- Describe replace-section windows as requiring at least 10 seconds without a 60-second maximum.
- Accept enable_safety_checker for Hailuo 02 Pro image-to-video and Wan 2.7 video edit requests.
- Remove guidance that directs users to install a deleted CLI release and render pinned installation examples from the current release version.


## [v0.10.1](https://github.com/runapi-ai/cli/releases/tag/v0.10.1) - 2026-08-12

### Added
- Add the `seedream decompose-layers` command with generated request validation.
- Add Seedance 2.5 model selection, request fields, and validation to the Seedance command.

### Fixed
- Show conditional model rules and nested input object fields from the generated Input Contract, reject the removed files upload command with canonical guidance, and keep root help capability-neutral.


## [v0.10.0](https://github.com/runapi-ai/cli/releases/tag/v0.10.0) - 2026-08-10

### Breaking
- Document the 300-character prompt limit for OmniHuman audio-to-video requests.
  Migration: Upgrade the CLI and keep OmniHuman audio-to-video prompts at 300 characters or fewer.

### Added
- Add create, poll, and task lookup commands for Suno music inspiration.

### Changed
- Update Seedream 5 Lite output quality constraints in generated CLI help.


## [v0.9.0](https://github.com/runapi-ai/cli/releases/tag/v0.9.0) - 2026-08-07

### Added
- Add audio transcription commands with multipart inputs and JSON, text, and subtitle output preservation.
- Add text-to-video and image-to-video commands for MiniMax H3.
- Add Qwen 3 text-to-image and image editing commands with generated contract help.
- Add s2.1-pro and MP3 or WAV output fields to Fish Audio text-to-speech help.

### Changed
- Update Grok Imagine Preview resolution and reference image constraints.


## [v0.8.7](https://github.com/runapi-ai/cli/releases/tag/v0.8.7) - 2026-08-06

### Added
- Add CLI commands for stitching audio, remastering audio, and adding samples from a selected time range.

### Fixed
- Show the optional PixVerse enable_audio field for text-to-video and image-to-video requests.


## [v0.8.6](https://github.com/runapi-ai/cli/releases/tag/v0.8.6) - 2026-08-04

### Added
- Add PixVerse commands for text-to-video, image-to-video, reference-guided video, transitions, and video extension.

### Changed
- Support more concurrent local listeners with lower idle polling frequency and immediate event draining.

### Fixed
- Honor the server's Retry-After delay when retrying local listener requests.


## [v0.8.5](https://github.com/runapi-ai/cli/releases/tag/v0.8.5) - 2026-07-31

### Removed
- Remove seedance-v1-lite from Seedance CLI contract metadata.
  Migration: Use seedance-v1-pro or another supported Seedance model.

### Fixed
- Acknowledge each valid Local Callback Listener event before forwarding so local HTTP failures do not replay or block later events.


## [v0.8.4](https://github.com/runapi-ai/cli/releases/tag/v0.8.4) - 2026-07-29

### Removed
- Remove seedance-v1-lite from Seedance CLI contract metadata.
  Migration: Use seedance-v1-pro or another supported Seedance model.


## [v0.8.3](https://github.com/runapi-ai/cli/releases/tag/v0.8.3) - 2026-07-28

### Changed
- Describe and validate the documented Gemini Omni, Grok Imagine, and Topaz request fields.

### Fixed
- Expose supported Wan Flash image-to-video duration values in generated command metadata; request defaults remain API-applied.


## [v0.8.2](https://github.com/runapi-ai/cli/releases/tag/v0.8.2) - 2026-07-28

### Added
- Add public commands for current Price Schedules and task reservation quotes.
- Add Flux 2 Max text-to-image and remix-image model options with their supported request constraints.
- Expose Kling O1 models and reference image, reference video, reference role, and audio-preservation fields in generated Kling commands.

### Changed
- Send the CLI version during browser sign-in so the authorization page can identify an available update and link to its release.


## [v0.8.1](https://github.com/runapi-ai/cli/releases/tag/v0.8.1) - 2026-07-23

### Added
- Add Kling 2.6 motion-control model and conditional field requirements to generated Kling command help.


## [v0.8.0](https://github.com/runapi-ai/cli/releases/tag/v0.8.0) - 2026-07-23

### Added
- Add the Kling V3 Omni model, output resolution, sound, duration, aspect ratio, and frame constraints to generated Kling command help.
- Add seven Producer FUZZ versions to generated text-to-music model help and validation.
- Add CLI support for continuing completed Kling v2.5 Turbo videos.


## [v0.7.0](https://github.com/runapi-ai/cli/releases/tag/v0.7.0) - 2026-07-22

### Added
- Add Kling 2.6 model, mode, sound, duration, and frame constraints to generated Kling command help.
- Add the Midjourney extend-video command with task creation, polling, and public input help.
- Add Flux text-to-image and remix-image commands with generated request validation and task polling.
- Expose Veo 3.1 Lite model and input constraints in generated CLI help.
- Add Qwen Image text-to-image, remix-image, and edit-image commands with generated contract help.


## [v0.6.0](https://github.com/runapi-ai/cli/releases/tag/v0.6.0) - 2026-07-21

### Added
- Expose request-scoped reference audio entries for Fish Audio text-to-speech input files.
- Add lyric blending command flags and generated contract help.


## [v0.5.0](https://github.com/runapi-ai/cli/releases/tag/v0.5.0) - 2026-07-20

### Breaking
- Replace Grok Imagine image-to-video `source_image_urls` with scalar `source_image_url`.
  Migration: Pass `--source-image-url URL` or provide `source_image_url` in JSON input.

### Added
- Add the synchronous `runapi midjourney shorten-prompt` command with generated input validation and help.
- Add synchronous text-to-speech commands for OpenAI TTS and Fish Audio.
- Expose model and text input help from the generated contract.
- Add Gemini Omni Flash Preview model selection and model-specific text-to-video help.
- Add the gemini-tts text-to-speech command with generated input help and validation.
- Add Seedream 5 Pro text-to-image and edit-image models to CLI help and validation.
- Expose advanced stem separation mode and supported stem names in CLI help and validation.
- Add the Producer text-to-music command with generated contract help and typed SDK wiring.

### Changed
- Expose Seedream 5-Lite `output_format` values and default in CLI help and validation.
- Include minimum and maximum item counts for constrained array fields in generated CLI metadata and help.

### Fixed
- Preserve API-provided error codes in JSON output and omit the code when the response does not provide one.
- Classify command exit and retry behavior by HTTP status or SDK error type instead of generating substitute codes.


## [v0.4.1](https://github.com/runapi-ai/cli/releases/tag/v0.4.1) - 2026-07-20

### Added
- Add `runapi listen --rotate-secret` for explicit per-key Listen Signing Secret recovery.

### Changed
- Verify the selected key echoed by the API, print only the rotated secret, and document listener restart behavior.


## [v0.4.0](https://github.com/runapi-ai/cli/releases/tag/v0.4.0) - 2026-07-18

### Changed
- Publish precompiled Windows amd64 and arm64 archives containing `runapi.exe`.
- Update CLI Go module dependencies to the latest published SDK releases.

## [v0.3.1](https://github.com/runapi-ai/cli/releases/tag/v0.3.1) - 2026-07-17

### Changed
- Expose the Fast model and its request constraints in Grok Imagine CLI help and validation.

## [v0.3.0](https://github.com/runapi-ai/cli/releases/tag/v0.3.0) - 2026-07-17

### Added
- Add Midjourney commands for image generation, editing, image-to-video, image-to-prompt, and seed lookup.
- Add interactive and JSON API key discovery, project `.runapi.toml` selection, positional forwarding URLs, and per-key Listen Signing Secret output.

### Security
- Scope callback delivery, listener limits, and signing secrets to the explicitly selected API key.
- Stop listeners when credentials or selected keys become unusable instead of silently selecting another key.

### Upgrade
- Existing listener users must update the CLI, run `runapi login` again, update their webhook secret, and restart local listeners.

## [v0.2.17](https://github.com/runapi-ai/cli/releases/tag/v0.2.17) - 2026-07-16

### Changed
- Add CLI contract metadata for Kling V3 Turbo text-to-video and image-to-video.
- Include generated enum validation for duration, aspect ratio, and output resolution.
- Refresh the CLI generated contract so Grok Imagine text-to-video and image-to-video commands recognize `grok-imagine-video-1.5-preview`.

## [v0.2.16](https://github.com/runapi-ai/cli/releases/tag/v0.2.16) - 2026-07-08

### Changed
- Refresh bundled CLI contract metadata for current SDK validation.

## [v0.2.15](https://github.com/runapi-ai/cli/releases/tag/v0.2.15) - 2026-07-08

### Changed
- Refresh the CLI Seedance commands to depend on the published Seedance Go SDK release.

## [v0.2.14](https://github.com/runapi-ai/cli/releases/tag/v0.2.14) - 2026-07-07

### Added
- Add Nano Banana 2 Lite command metadata.

### Changed
- Publish v0.2.14.

## [v0.2.12](https://github.com/runapi-ai/cli/releases/tag/v0.2.12), [v0.2.13](https://github.com/runapi-ai/cli/releases/tag/v0.2.13) - 2026-07-02

### Fixed
- Command help and input validation now reflect current field names and allowed values from the RunAPI request contract.

## [v0.2.11](https://github.com/runapi-ai/cli/releases/tag/v0.2.11) - 2026-06-25

### Added
- Upload local media file paths automatically in CLI create commands before task creation.

### Changed
- Preserve explicit JSON null entries in media arrays while processing local file uploads.

## [v0.2.10](https://github.com/runapi-ai/cli/releases/tag/v0.2.10) - 2026-06-18

### Added
- File upload command
- Universal account and files resources

## [v0.2.9](https://github.com/runapi-ai/cli/releases/tag/v0.2.9) - 2026-06-01

### Changed
- Align CLI with upstream Input Contract and public API vocabulary changes
- Update all SDK dependencies to latest versions

## [v0.2.5](https://github.com/runapi-ai/cli/releases/tag/v0.2.5) - 2026-05-22

### Changed
- Build the CLI against RunAPI SDK artifacts v0.2.4.
- Refresh CLI README and public release metadata.

## [v0.2.3](https://github.com/runapi-ai/cli/releases/tag/v0.2.3), [v0.2.4](https://github.com/runapi-ai/cli/releases/tag/v0.2.4) - 2026-05-22

Initial release.

## [v0.2.2](https://github.com/runapi-ai/cli/releases/tag/v0.2.2) - 2026-05-20

Initial release.

## [v0.2.1](https://github.com/runapi-ai/cli/releases/tag/v0.2.1) - 2026-05-19

Initial release.
