# insta-go-sdk

A lightweight, unofficial Go SDK for the **Instagram Content Publishing API (v24.0+)**.

This SDK simplifies the process of publishing media to Instagram, managing background container creation and status polling so you can focus on your application logic.

[![Go Reference](https://pkg.go.dev/badge/github.com/JaiminBrahmbhatt/insta-go-sdk.svg)](https://pkg.go.dev/github.com/JaiminBrahmbhatt/insta-go-sdk)
[![Go](https://github.com/JaiminBrahmbhatt/insta-go-sdk/actions/workflows/go.yml/badge.svg)](https://github.com/JaiminBrahmbhatt/insta-go-sdk/actions/workflows/go.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Why use this SDK?

Publishing to Instagram requires a multi-step process: creating containers, waiting for processing, and finally publishing. This SDK handles that entire lifecycle for you:

- **Seamless Media Support**: Easily publish Images, Videos, Reels, and Carousels.
- **Smart Container Management**: Automatically polls Instagram's servers until your media is ready for publication.
- **API Reliability**: Corrects common parameter formatting issues (like media type specific requirements) that often cause 400 errors.
- **Zero Dependencies**: Pure Go. No bloat.

## Installation

```bash
go get github.com/JaiminBrahmbhatt/insta-go-sdk
```

## 🛠️ Quick Start

```go
package main

import (
    "context"
    "log"
    instagram "github.com/JaiminBrahmbhatt/insta-go-sdk"
)

func main() {
    sdk, _ := instagram.NewSDK(instagram.Config{
        AccessToken: "YOUR_ACCESS_TOKEN",
        IGUserID:    "YOUR_INSTAGRAM_USER_ID",
    })

    // Publish a single image
    mediaID, err := sdk.PublishSinglePost(context.Background(), instagram.Post{
        ImageURL: "https://example.com/photo.jpg",
        Caption:  "Hello from Go! 📸 #golang",
        Type:     instagram.MediaTypeImage,
    })

    if err != nil {
        log.Fatal(err)
    }
    log.Printf("Successfully published! Media ID: %s", mediaID)
}
```

## Supported Post Types

### Carousel

```go
carousel := instagram.CarouselPost{
    Caption: "A beautiful collection 🌅",
    Items: []instagram.Post{
        {ImageURL: "https://example.com/1.jpg", Type: instagram.MediaTypeImage},
        {ImageURL: "https://example.com/2.jpg", Type: instagram.MediaTypeImage},
    },
}
mediaID, err := sdk.PublishCarousel(context.Background(), carousel)
```

### Reels & Video

```go
reel := instagram.Post{
    VideoURL: "https://example.com/video.mp4",
    Caption:  "Fresh Reel! 🎬",
    Type:     instagram.MediaTypeReels,
}
mediaID, err := sdk.PublishSinglePost(context.Background(), reel)
```

### Location Tagging

You can attach a location (Facebook Page ID) to single posts and carousels. The `location_id` must be a **numeric** string (e.g. a Facebook Page ID for a place). Invalid formats are rejected before the API is called.

```go
// Single image with location
post := instagram.Post{
    ImageURL:   "https://example.com/eiffel-tower.jpg",
    Caption:    "Amazing view from the top!",
    LocationID: "105646049475744", // Facebook Page ID for the location
    Type:       instagram.MediaTypeImage,
}
mediaID, err := sdk.PublishSinglePost(context.Background(), post)

// Carousel with location
carousel := instagram.CarouselPost{
    Caption:    "Weekend in Paris 🌅",
    LocationID: "105646049475744",
    Items: []instagram.Post{
        {ImageURL: "https://example.com/1.jpg", Type: instagram.MediaTypeImage},
        {ImageURL: "https://example.com/2.jpg", Type: instagram.MediaTypeImage},
    },
}
mediaID, err := sdk.PublishCarousel(context.Background(), carousel)
```

Leave `LocationID` empty to omit location tagging. To find location IDs, use Facebook's [Places Search](https://developers.facebook.com/docs/instagram-api/guides/content-publishing#location-tagging) or the Graph API.

## Configuration

| Parameter     | Type       | Description                                               |
| ------------- | ---------- | --------------------------------------------------------- |
| `AccessToken` | `string`   | User Access Token with `instagram_content_publish` scope. |
| `IGUserID`    | `string`   | The ID of the Instagram Professional Account.             |
| `APIVersion`  | `string`   | Defaults to `v24.0`.                                      |
| `HTTPTimeout` | `duration` | Defaults to `30s`.                                        |

## Requirements

1. **Professional Account**: An Instagram Business or Creator account linked to a Facebook Page.
2. **Facebook App**: A registered App on the Meta for Developers portal.
3. **Permissions**: `instagram_basic` and `instagram_content_publish`.
4. **Public URLs**: Instagram's servers must be able to reach your media URLs. For local testing, use [ngrok](https://ngrok.com).

## 📄 License

MIT License. See [LICENSE](LICENSE) for details.
