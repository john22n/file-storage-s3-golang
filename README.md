# Tubely

Tubely is a Go video library where users create drafts, upload thumbnails and MP4s, and watch their videos in the browser. Go handles uploads, but the player fetches video bytes directly from CloudFront. That keeps playback traffic off the application server.

[Run locally](#run-locally) · [Database relationships](#database-relationships) · [Upload and playback](#upload-and-playback) · [Learning path](#learning-path)

## System architecture

The [Go server](main.go) serves the web app and [thumbnail files](handler_upload_thumbnail.go) from disk. SQLite stores account data and media URLs. [Video uploads](handler_upload_video.go) go to Amazon S3, and CloudFront serves the processed files. The diagrams assume the S3 bucket is the distribution’s origin, which you configure outside this repository.

![Architecture: the browser sends uploads to Go and requests playback from CloudFront](architecture.svg)

## Run locally

Install [Go 1.27.2 or later](https://go.dev/doc/install) and a C compiler for the [SQLite driver](go.mod). Video uploads also require [FFmpeg](https://ffmpeg.org/download.html) with both `ffmpeg` and `ffprobe` on your `PATH`.

### Configure the server

Create `.env` in the repository root. Replace `JWT_SECRET` with a random value you generate locally, for example with `openssl rand -hex 32`. Keep `.env` out of version control.

```dotenv
DB_PATH=./tubely.db
JWT_SECRET=replace-with-a-random-secret
PLATFORM=local
FILEPATH_ROOT=./app
ASSETS_ROOT=./assets
PORT=8080
S3_BUCKET=your-video-bucket
S3_REGION=us-east-1
S3_CF_DISTRO=https://example.cloudfront.net
```

[Startup](main.go) requires all nine settings. You can use the example AWS values to try accounts, drafts and thumbnails locally. Keep `PLATFORM=local` to disable the [development database reset](reset.go).

For **video upload and playback**, set the actual bucket name, region and CloudFront base URL, including `https://` and no trailing slash. Configure credentials through the AWS SDK’s default credential chain, such as a local AWS profile. The app needs `s3:PutObject` on the destination objects, and CloudFront needs read access to the bucket.

### Start the app

From the repository root, run:

```bash
go mod download
go run .
```

Open [localhost:8080/app/](http://localhost:8080/app/). On first launch, the server creates the [SQLite tables](internal/database/database.go) and the [assets directory](assets.go).

### Try a draft

1. Select **Signup**, log in, and select **Create Draft** after entering a title and description.
2. Upload a JPEG or PNG. Reload the page and reopen the draft to check that the thumbnail persists.
3. With AWS configured, upload an MP4. In the browser’s Network tab, check that the player requests the video from your CloudFront domain.

For sample media, run `bash samplesdownload.sh` in a second terminal. The [download script](samplesdownload.sh) uses `curl` to save horizontal and vertical examples under `samples/`.

## Database relationships

Each account can have any number of videos and refresh tokens. Both tables reference `users.id` through `user_id`. The [schema](internal/database/database.go) requires a user ID for every refresh token but allows a null video owner. The [draft handler](handler_video_meta.go) always assigns the signed-in user’s ID.

![Entity relationship diagram showing the columns and keys of users, videos and refresh_tokens](database.svg)

A draft can exist before either upload because `thumbnail_url` and `video_url` can both be null. The [token store](internal/database/refresh_tokens.go) tracks expiration and revocation separately, so revoking a session leaves the user’s videos intact.

## Upload and playback

1. The [browser](app/app.js) sends the MP4 and a bearer token to `POST /api/video_upload/{videoID}`. The [upload handler](handler_upload_video.go) checks the token and video owner. It limits the entire request to 1 GiB.
2. `ffprobe` reads the dimensions so Go can choose a `landscape/`, `portrait/` or `other/` key prefix. FFmpeg moves the MP4 index to the front with `faststart`, allowing playback to begin before the full download finishes.
3. After S3 accepts the file, Go saves the [CloudFront URL](assets.go) in SQLite. The browser refreshes the video record and loads that URL into the player. On a cache hit, CloudFront can serve the bytes without contacting S3.

![UML sequence showing upload, processing, the metadata refresh and playback on a CloudFront cache miss](video-sequence.svg)

**Access and cleanup:** The API checks ownership, but the player uses an unsigned CloudFront URL. Access to that URL depends on the distribution’s settings. [Deleting a video](handler_video_meta.go) removes the database record and leaves the local thumbnail and S3 object in place.

## Learning path

This project builds on the starter app from Boot.dev’s [Learn File Servers and CDNs with S3 and CloudFront](https://www.boot.dev/courses/learn-file-servers-s3-cloudfront-golang). The seven feature commits below follow the move from local file storage to CDN delivery. Five-minute presigned S3 links were an intermediate step. The current app stores CloudFront URLs instead.

![UML activity diagram tracing the seven feature commits from SQLite timestamps to CloudFront delivery](learning-path.svg)
