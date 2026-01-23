package dnslast

var Version string = "v0.1.0"
var info = "dnslast --  Copyright (C) 2026  Steffen Fritz"

var license = `This program comes with ABSOLUTELY NO WARRANTY.
This is free software under GPL-3.0, and you are welcome to 
redistribute it under certain conditions. See license file.`

var contact = `For bugs and feature requests use the tracker at github.com/steffenfritz/dnslast`
var versionmsg = info + "\n\nVersion: " + Version + "\n\n" + license + "\n\n" + contact + "\n"

// Version prints the version string and the short license
func PrintInfo() {
	println(versionmsg)

}
