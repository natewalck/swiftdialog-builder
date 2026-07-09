package main

import (
	"bytes"
	"context"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os/exec"
	"time"
)

type Option struct {
	Flag   string
	Label  string
	Desc   string
	Type   string   // text, number, select, bool, multi
	Values []string // select choices
}

type Section struct {
	Title   string
	Options []Option
}

type PageData struct {
	Common   []Option
	Sections []Section
}

var common = []Option{
	{"title", "Title", "Dialog title", "text", nil},
	{"message", "Message", "Dialog message (supports markdown)", "text", nil},
	{"icon", "Icon", "File path, URL, or SF=symbol.name", "text", nil},
	{"style", "Style", "", "select", []string{"presentation", "mini", "centered", "alert", "caution", "warning"}},
	{"button1text", "Button 1 Text", "OK", "text", nil},
	{"button2text", "Button 2 Text", "Cancel", "text", nil},
}

var sections = []Section{
	{"Message & Help", []Option{
		{"subtitle", "Subtitle", "Subtitle text", "text", nil},
		{"messagealignment", "Message Alignment", "", "select", []string{"left", "centre", "center", "right"}},
		{"messageposition", "Message Position", "", "select", []string{"top", "centre", "center", "bottom"}},
		{"titlefont", "Title Font", "e.g. size=28 weight=bold", "text", nil},
		{"messagefont", "Message Font", "e.g. size=16 name=Courier", "text", nil},
		{"helpmessage", "Help Message", "Content for help button", "text", nil},
		{"helpimage", "Help Image", "Image path/URL", "text", nil},
		{"helpsheetbuttontext", "Help Sheet Button", "Dismiss text", "text", nil},
		{"helpalignment", "Help Alignment", "", "select", []string{"left", "centre", "center", "right"}},
	}},
	{"Icon", []Option{
		{"iconsize", "Size", "Pixels", "number", nil},
		{"iconalpha", "Alpha", "0.0 - 1.0", "number", nil},
		{"iconalttext", "Alt Text", "Accessibility label", "text", nil},
		{"overlayicon", "Overlay Icon", "File path or URL", "text", nil},
		{"hideicon", "Hide Icon", "", "bool", nil},
		{"centreicon", "Centre Icon", "", "bool", nil},
	}},
	{"Banner", []Option{
		{"bannerimage", "Image", "File path or URL", "text", nil},
		{"bannertitle", "Title", "Text in banner", "text", nil},
		{"bannertext", "Text", "Text in banner area", "text", nil},
		{"bannerheight", "Height", "Pixels", "number", nil},
	}},
	{"Buttons", []Option{
		{"button1action", "Button 1 Action", "URL to open", "text", nil},
		{"button1symbol", "Button 1 Symbol", "SF Symbol name", "text", nil},
		{"button2action", "Button 2 Action", "URL", "text", nil},
		{"button2symbol", "Button 2 Symbol", "SF Symbol name", "text", nil},
		{"infobuttontext", "Info Button Text", "Label", "text", nil},
		{"infobuttonaction", "Info Button Action", "URL", "text", nil},
		{"infobuttonsymbol", "Info Button Symbol", "SF Symbol name", "text", nil},
		{"buttonstyle", "Button Layout", "", "select", []string{"center", "centre", "stack"}},
		{"buttonsize", "Button Size", "", "select", []string{"mini", "small", "regular", "large"}},
		{"buttontextsize", "Button Text Size", "Font size", "number", nil},
		{"button2", "Show Button 2", "", "bool", nil},
		{"infobutton", "Show Info Button", "", "bool", nil},
		{"button1disabled", "Button 1 Disabled", "", "bool", nil},
		{"button2disabled", "Button 2 Disabled", "", "bool", nil},
		{"quitoninfo", "Quit On Info", "", "bool", nil},
	}},
	{"Input Fields", []Option{
		{"textfield", "Text Field", "label,required,secure,prompt=\"...\",name=\"...\"", "multi", nil},
		{"checkbox", "Checkbox", "Label text", "multi", nil},
		{"checkboxstyle", "Checkbox Style", "", "select", []string{"default", "checkbox", "switch"}},
		{"textfieldlivevalidation", "Live Validation", "", "bool", nil},
	}},
	{"Select Lists", []Option{
		{"selecttitle", "Title", "Name for select list", "text", nil},
		{"selectvalues", "Values", "Comma-separated", "text", nil},
		{"selectdefault", "Default", "Default value", "text", nil},
		{"selectstyle", "Style", "", "select", []string{"list", "radio", "searchable", "multiselect"}},
	}},
	{"Timer & Progress", []Option{
		{"timer", "Timer", "Seconds", "number", nil},
		{"progress", "Progress", "Value (0-100)", "number", nil},
		{"progresstext", "Progress Text", "Text below bar", "text", nil},
		{"progresstextalignment", "Progress Align", "", "select", []string{"left", "right"}},
		{"hidetimerbar", "Hide Timer Bar", "", "bool", nil},
		{"hidetimer", "Hide Timer", "", "bool", nil},
	}},
	{"Images & Media", []Option{
		{"image", "Image", "File path or URL", "multi", nil},
		{"imagecaption", "Image Caption", "Caption text", "text", nil},
		{"video", "Video", "File path or URL", "text", nil},
		{"videocaption", "Video Caption", "Caption text", "text", nil},
		{"sound", "Sound", "Audio file or URL", "text", nil},
		{"autoplay", "Autoplay", "", "bool", nil},
		{"showsoundcontrols", "Sound Controls", "", "bool", nil},
	}},
	{"Window", []Option{
		{"width", "Width", "Pixels", "number", nil},
		{"height", "Height", "Pixels", "number", nil},
		{"position", "Position", "", "select", []string{"topleft", "left", "bottomleft", "top", "center", "bottom", "topright", "right", "bottomright"}},
		{"positionoffset", "Position Offset", "Pixels", "number", nil},
		{"appearance", "Appearance", "", "select", []string{"dark", "light"}},
		{"windowbuttons", "Window Buttons", "close,min,max", "text", nil},
		{"small", "Small (-25%)", "", "bool", nil},
		{"big", "Big (+25%)", "", "bool", nil},
		{"fullscreen", "Fullscreen", "", "bool", nil},
		{"moveable", "Moveable", "", "bool", nil},
		{"ontop", "Always On Top", "", "bool", nil},
		{"resizable", "Resizable", "", "bool", nil},
		{"showonallscreens", "All Screens", "", "bool", nil},
	}},
	{"Background", []Option{
		{"background", "Image", "File path", "text", nil},
		{"bgalpha", "Alpha", "0.0 - 1.0", "number", nil},
		{"bgposition", "Position", "", "select", []string{"topleft", "left", "bottomleft", "top", "center", "bottom", "topright", "right", "bottomright"}},
		{"bgfill", "Fill", "", "select", []string{"fill", "fit"}},
		{"bgscale", "Scale", "", "select", []string{"fill", "fit"}},
		{"screenbackground", "Screen Background", "File or URL", "text", nil},
		{"blurscreen", "Blur Screen", "", "bool", nil},
	}},
	{"Lists", []Option{
		{"listitem", "List Item", "Label text", "multi", nil},
		{"liststyle", "Style", "", "select", []string{"expanded", "compact"}},
		{"enablelistselect", "Enable Selection", "Behavior", "text", nil},
	}},
	{"Info & Web", []Option{
		{"infotext", "Info Text", "Replaces info button", "text", nil},
		{"infobox", "Info Box", "Content", "text", nil},
		{"webcontent", "Web Content", "URL", "text", nil},
	}},
	{"Notification & Dock", []Option{
		{"notification", "Notification", "Text", "text", nil},
		{"identifier", "Identifier", "Notification ID", "text", nil},
		{"remove", "Remove", "Notification to remove", "text", nil},
		{"dockicon", "Dock Icon", "File or URL", "text", nil},
		{"dockiconbadge", "Dock Icon Badge", "Badge text", "text", nil},
		{"showdockicon", "Show Dock Icon", "", "bool", nil},
		{"enablenotificationsounds", "Notification Sounds", "", "bool", nil},
	}},
	{"Advanced", []Option{
		{"quitkey", "Quit Key", "Character", "text", nil},
		{"key", "Auth Key", "Key string", "text", nil},
		{"jsonfile", "JSON File", "File path", "text", nil},
		{"jsonstring", "JSON String", "JSON config", "text", nil},
		{"commandfile", "Command File", "File path", "text", nil},
		{"displaylog", "Display Log", "File path", "text", nil},
		{"loghistory", "Log History", "Entries", "number", nil},
		{"vieworder", "View Order", "CSV", "text", nil},
		{"debug", "Debug", "Optional color", "text", nil},
		{"onadvance", "On Advance", "Shell command", "text", nil},
		{"json", "JSON Output", "", "bool", nil},
		{"verbose", "Verbose Logging", "", "bool", nil},
		{"jh", "jamfHelper Mode", "", "bool", nil},
		{"mini", "Mini Mode", "", "bool", nil},
		{"eula", "EULA Mode", "", "bool", nil},
		{"presentation", "Presentation Mode", "", "bool", nil},
		{"ignorednd", "Ignore DND", "", "bool", nil},
		{"loginwindow", "Login Window", "", "bool", nil},
		{"hidedefaultkeyboardaction", "Hide Default Keys", "", "bool", nil},
		{"alwaysreturninput", "Always Return Input", "", "bool", nil},
		{"hideotherapps", "Hide Other Apps", "", "bool", nil},
	}},
}

func main() {
	tmpl := template.Must(template.ParseFiles("templates/index.gohtml"))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl.Execute(w, PageData{Common: common, Sections: sections})
	})
	http.HandleFunc("/launch", handleLaunch)

	log.Println("swiftDialog Builder → http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

type launchReq struct {
	Args []string `json:"args"`
}

func handleLaunch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", 405)
		return
	}
	var req launchReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, "/usr/local/bin/dialog", req.Args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
			stderr.WriteString(err.Error())
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"stdout":   stdout.String(),
		"stderr":   stderr.String(),
		"exitCode": exitCode,
	})
}
