ffmpegthumbnailer.exe extracts thumbnails from shared videos that dms.exe can send to the device or client application
Tested on Samsung Blu-ray player and BubbleUPnP.

IMPORTANT: For this to work, the Windows 1.7.2 version of DMS.exe must be recompiled after modifying dms.go.
For testing, a simple modification of the serveIcon function in dms.go is enough:

func (me *Server) serveIcon(w http.ResponseWriter, r *http.Request) {
	filePath := me.filePath(r.URL.Query().Get("path"))
	c := r.URL.Query().Get("c")
	if c == "" {
		c = "png"
	}

	args := []string{}
	_, fqThumbnail := os.LookupEnv("DMS_THUMBNAIL_FULLQUALITY")
	if fqThumbnail {
		args = append(args, "-s", "0", "-q", "10")
	}

	_, randThumbnail := os.LookupEnv("DMS_THUMBNAIL_RANDOM")
	if randThumbnail {
		args = append(args, "-t", strconv.Itoa(rand.Intn(100)))
	}

	// Use a Windows temporary file instead of /dev/stdout
	thumbPath := filepath.Join(os.TempDir(), "dms_thumb_"+strconv.Itoa(rand.Int())+".jpg")
	args = append(args, "-i", filePath, "-o", thumbPath, "-c"+c)

	cmd := exec.Command("ffmpegthumbnailer", args...)
	// cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		// default icon if ffmpegthumbnailer fails
		w.Header().Set("Content-Type", me.Icons[0].Mimetype)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(me.Icons[0].Bytes))
		return
	}

	// read the generated temporary file and serve it
	thumbBytes, err := os.ReadFile(thumbPath)
	if err != nil {
		// fallback if read fails
		w.Header().Set("Content-Type", me.Icons[0].Mimetype)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(me.Icons[0].Bytes))
		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	http.ServeContent(w, r, "", time.Now(), bytes.NewReader(thumbBytes))
}

In this case the thumbnails are saved in %temp% and are not deleted.
To use a dedicated temporary folder and delete that folder when DMS.exe closes, see my modified version of dms.go

In the case of BubbleUPnP, it may be necessary to clear the application cache, because if the folder has already been browsed the default thumbnail may have been kept in cache.

CHANGES IN DMS.GO:
  Declaration variable ThumbDir
  Add func init() before func (me *Server) serveIcon (Creating the temporary folder)
  Edit func (me *Server) serveIcon (Use a Windows temporary file instead of /dev/stdout)
  Edit func (srv *Server) Close() (Cleaning thumbnails)

