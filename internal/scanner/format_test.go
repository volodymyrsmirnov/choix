package scanner

import "testing"

func TestDetectFromExt(t *testing.T) {
	cases := []struct {
		name   string
		want   FormatInfo
		wantOK bool
	}{
		// photos
		// camera RAWs: every one is stored as format "raf"
		{"IMG_0001.RAF", FormatInfo{Kind: "photo", Format: "raf", Raw: true}, true},
		{"IMG_0001.raf", FormatInfo{Kind: "photo", Format: "raf", Raw: true}, true},
		{"clip.DNG", FormatInfo{Kind: "photo", Format: "raf", Raw: true}, true},
		{"IMG_0001.CR2", FormatInfo{Kind: "photo", Format: "raf", Raw: true}, true},
		{"IMG_0001.cr3", FormatInfo{Kind: "photo", Format: "raf", Raw: true}, true},
		{"IMG_0001.Cr3", FormatInfo{Kind: "photo", Format: "raf", Raw: true}, true},
		{"DSC_0001.NEF", FormatInfo{Kind: "photo", Format: "raf", Raw: true}, true},
		{"DSCN0001.nrw", FormatInfo{Kind: "photo", Format: "raf", Raw: true}, true},
		{"DSC00001.ARW", FormatInfo{Kind: "photo", Format: "raf", Raw: true}, true},
		{"P0000001.ORF", FormatInfo{Kind: "photo", Format: "raf", Raw: true}, true},
		{"P1000001.RW2", FormatInfo{Kind: "photo", Format: "raf", Raw: true}, true},
		{"IMGP0001.PEF", FormatInfo{Kind: "photo", Format: "raf", Raw: true}, true},
		{"shot.heic", FormatInfo{Kind: "photo", Format: "heic"}, true},
		{"shot.HEIF", FormatInfo{Kind: "photo", Format: "heic"}, true},
		{"holiday.jpg", FormatInfo{Kind: "photo", Format: "jpeg"}, true},
		{"holiday.JPEG", FormatInfo{Kind: "photo", Format: "jpeg"}, true},
		{"diagram.png", FormatInfo{Kind: "photo", Format: "png"}, true},
		{"scan.tiff", FormatInfo{Kind: "photo", Format: "jpeg"}, true}, // tiff treated as photo, format jpeg-family for now
		{"scan.tif", FormatInfo{Kind: "photo", Format: "jpeg"}, true},
		// videos
		{"clip.mov", FormatInfo{Kind: "video", Format: "mov"}, true},
		{"clip.MOV", FormatInfo{Kind: "video", Format: "mov"}, true},
		{"reel.mp4", FormatInfo{Kind: "video", Format: "mp4"}, true},
		{"reel.M4V", FormatInfo{Kind: "video", Format: "mp4"}, true},
		// non-media
		{"notes.txt", FormatInfo{}, false},
		{"sidecar.xmp", FormatInfo{}, false},
		{"thumbs.db", FormatInfo{}, false},
		{"no-extension", FormatInfo{}, false},
		// RAWs not supported (spec 2026-12-01 §3)
		{"SAM_0001.SRW", FormatInfo{}, false},
		{"CRW_0001.CRW", FormatInfo{}, false},
		{"SDIM0001.X3F", FormatInfo{}, false},
		{".hidden", FormatInfo{}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := DetectFromExt(tc.name)
			if ok != tc.wantOK {
				t.Fatalf("DetectFromExt(%q) ok=%v, want %v", tc.name, ok, tc.wantOK)
			}
			if ok && got != tc.want {
				t.Errorf("DetectFromExt(%q) = %+v, want %+v", tc.name, got, tc.want)
			}
		})
	}
}

func TestIsRaw(t *testing.T) {
	for _, name := range []string{"a.raf", "a.DNG", "a.cr2", "a.CR3", "a.nef", "a.NRW", "a.arw", "a.orf", "a.rw2", "a.Pef", "dir/x.ARW"} {
		if !IsRaw(name) {
			t.Errorf("IsRaw(%q) = false; want true", name)
		}
	}
	for _, name := range []string{"a.jpg", "a.jpeg", "a.heic", "a.tif", "a.tiff", "a.png", "a.mov", "a.mp4", "a.srw", "a.txt", "raf", "a.raf.jpg", "dir.cr3/file", ""} {
		if IsRaw(name) {
			t.Errorf("IsRaw(%q) = true; want false", name)
		}
	}
}
