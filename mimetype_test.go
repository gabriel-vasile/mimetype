package mimetype

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"mime"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
)

// testcases are used for correctness and benchmarks.
// testcase data is provided as a string for convenience,
// but that makes benchmarks allocate more. It can be observed
// for testcases that call fromDisk. Those allocate more because
// they read a lot from disk.
type testcase struct {
	name         string
	data         string
	expectedMIME string
}

var testcases = []testcase{
	{"3gpp2", "\x00\x00\x00\x18ftyp3g24", "video/3gpp2"},
	{"3gpp2 without ftyp", "\x00\x00\x00\x18mtyp3g24", "application/octet-stream"},
	{"3gp", "\x00\x00\x00\x18ftyp3gp1", "video/3gpp"},
	{
		"3mf",
		`<?xml version="1.0"?><model xmlns="http://schemas.microsoft.com/3dmanufacturing/core/2015/02">`,
		"application/vnd.ms-package.3dmanufacturing-3dmodel+xml",
	},
	{"7z", "\x37\x7A\xBC\xAF\x27\x1C", "application/x-7z-compressed"},
	{"a", "\x21\x3C\x61\x72\x63\x68\x3E", "application/x-archive"},
	{"aac 1", "\xFF\xF1", "audio/aac"},
	{"aac 2", "\xFF\xF9", "audio/aac"},
	{"accdb", offset(4, "Standard ACE DB"), "application/x-msaccess"},
	{"aiff", "\x46\x4F\x52\x4D\x00\x00\x00\x00\x41\x49\x46\x46\x00", "audio/aiff"},
	{"aiff-c", "\x46\x4F\x52\x4D\x00\x00\x00\x00\x41\x49\x46\x43\x00", "audio/aiff"},
	{"amf", `<?xml version="1.0"?><amf>`, "application/x-amf"},
	{"amr", "\x23\x21\x41\x4D\x52", "audio/amr"},
	{"ape", "\x4D\x41\x43\x20\x96\x0F\x00\x00\x34\x00\x00\x00\x18\x00\x00\x00\x90\xE3", "audio/ape"},
	{"apk app-metadata.properties", fromDisk("app-metadata.apk"), "application/vnd.android.package-archive"},
	{"apk zipflinger", fromDisk("zipflinger.apk"), "application/vnd.android.package-archive"},
	{"apng", "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x01\xe0\x00\x00\x01\x90\b\x06\x00\x00\x00v\xf6\xb3T\x00\x00\x00\bacTL", "image/apng"},
	{"asf", "\x30\x26\xB2\x75\x8E\x66\xCF\x11\xA6\xD9\x00\xAA\x00\x62\xCE\x6C", "video/x-ms-asf"},
	{"atom", `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom">`, "application/atom+xml"},
	{"au", "\x2E\x73\x6E\x64", "audio/basic"},
	{"avi", "RIFF\x00\x00\x00\x00AVI LIST\x00", "video/x-msvideo"},
	{"avif", "\x00\x00\x00\x18ftypavif", "image/avif"},
	{"avis", "\x00\x00\x00\x18ftypavis", "image/avif"},
	{"bmp\x30", "BM            \x30\x00\x00\x00", "image/bmp"},
	{"bmp\x18", "BM            \x18\x00\x00\x00", "image/bmp"},
	{"bmp\x10", "BM            \x10\x00\x00\x00", "image/bmp"},
	{"bmp\x40", "BM            \x40\x00\x00\x00", "image/bmp"},
	{"bmp\x34", "BM            \x34\x00\x00\x00", "image/bmp"},
	{"bmp\x38", "BM            \x38\x00\x00\x00", "image/bmp"},
	{"bmp\x28", "BM            \x28\x00\x00\x00", "image/bmp"},
	{"bmp\x7C", "BM            \x7C\x00\x00\x00", "image/bmp"},
	{"bmp\x6C", "BM            \x6C\x00\x00\x00", "image/bmp"},
	{"bpg", "\x42\x50\x47\xFB", "image/bpg"},
	{"bufr", "BUFR   \x03", "application/bufr"},
	{"bz2", "\x42\x5A\x68", "application/x-bzip2"},
	{"cab", "MSCF\x00\x00\x00\x00", "application/vnd.ms-cab-compressed"},
	{"cab.is", "ISc(\x00\x00\x00\x01", "application/x-installshield"},
	{"cdf-doc", fromDisk("doc.doc"), "application/msword"},
	{"cdf-doc-cyrillic-xls-heuristic", fromDisk("doc-cyrillic-xls-heuristic.doc"), "application/msword"},
	{"cdf-xls", fromDisk("xls.xls"), "application/vnd.ms-excel"},
	{"cdf-msg", fromDisk("msg.msg"), "application/vnd.ms-outlook"},
	{"cdf-msi", fromDisk("msi.msi"), "application/x-ms-installer"},
	{"cdf-ppt", fromDisk("ppt.ppt"), "application/vnd.ms-powerpoint"},
	{"cdf-pub", fromDisk("pub.pub"), "application/vnd.ms-publisher"},
	{"chm", "ITSF\003\000\000\000\x60\000\000\000", "application/vnd.ms-htmlhelp"},
	{"class", "\xCA\xFE\xBA\xBE\x00\x00\x00\xFF", "application/x-java-applet"},
	{
		"crx",
		"Cr24\x00\x00\x00\x00\x01\x00\x00\x00\x0F\x00\x00\x00" + zeroes(16) + "\x50\x4B\x03\x04",
		"application/x-chrome-extension",
	},
	{
		"crx3",
		"Cr24\x03\x00\x00\x00\x08\x00\x00\x00" + zeroes(8) + "\x50\x4B\x03\x04",
		"application/x-chrome-extension",
	},
	{
		"csv",
		`1,2
"abc","def"
a,"b`,
		"text/csv",
	},
	{
		`csv with \r\n`,
		"1,2\r\n3,4\r\na,b",
		"text/csv",
	},
	{"cpio 7", "070707", "application/x-cpio"},
	{"cpio 1", "070701", "application/x-cpio"},
	{"cpio 2", "070702", "application/x-cpio"},
	{"cpio bin", "\xC7\x71____", "application/x-cpio"},
	{"cpio bin big endian", "\x71\xC7____", "application/x-cpio"},
	{"cyclonedx json", `{"bomFormat": "CycloneDX", "specVersion": "1.2"}`, "application/vnd.cyclonedx+json"},
	{"cyclonedx xml", `<?xml version="1.0"?> <bom xmlns="http://cyclonedx.org/schema/bom/1.1">`, "application/vnd.cyclonedx+xml"},
	{"dae", `<?xml version="1.0"?><COLLADA xmlns="http://www.collada.org/2005/11/COLLADASchema">`, "model/vnd.collada+xml"},
	// Byte 0 is the dBase type, byte 2 and 3 are month/day, byte 28 is the flags byte.
	{"dbf", "\x03\x00\x01\x01" + zeroes(24) + "\x00" + zeroes(39), "application/x-dbf"},
	{"dbf visual foxpro with memo", "\x30\x00\x01\x01" + zeroes(24) + "\x02" + zeroes(39), "application/x-dbf"},
	{"dbf visual foxpro with cdx, memo and dbc", "\x32\x00\x01\x01" + zeroes(24) + "\x07" + zeroes(39), "application/x-dbf"},
	{"dbf visual foxpro with unknown flag", "\x30\x00\x01\x01" + zeroes(24) + "\x08" + zeroes(39), "application/octet-stream"},
	{"dbf dbase with memo flag", "\x03\x00\x01\x01" + zeroes(24) + "\x02" + zeroes(39), "application/octet-stream"},
	{"dcm", offset(128, "\x44\x49\x43\x4D"), "application/dicom"},
	{"deb", "\x21\x3c\x61\x72\x63\x68\x3e\x0a\x64\x65\x62\x69\x61\x6e\x2d\x62\x69\x6e\x61\x72\x79", "application/vnd.debian.binary-package"},
	{"djvu", "\x41\x54\x26\x54\x46\x4F\x52\x4D\x00\x00\x00\x00DJVU", "image/vnd.djvu"},
	{"djvuM", "\x41\x54\x26\x54\x46\x4F\x52\x4D\x00\x00\x00\x00DJVM", "image/vnd.djvu"},
	{"djvuI", "\x41\x54\x26\x54\x46\x4F\x52\x4D\x00\x00\x00\x00DJVI", "image/vnd.djvu"},
	{"djvuTHUM", "\x41\x54\x26\x54\x46\x4F\x52\x4D\x00\x00\x00\x00THUM", "image/vnd.djvu"},
	{"docx", fromDisk("docx.docx"), "application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
	{"rpm 1", "\xed\xab\xee\xdb", "application/x-rpm"},
	{"rpm 2", "drpm", "application/x-rpm"},
	{"dwg", "\x41\x43\x31\x30\x32\x34", "image/vnd.dwg"},
	{"dxf1", "  0\x0ASECTION\x0A", "image/vnd.dxf"},
	{"dxf2", "  0\x0D\x0ASECTION\x0D\x0A", "image/vnd.dxf"},
	{"dxf3", "0\x0ASECTION\x0A", "image/vnd.dxf"},
	{"dxf4", "0\x0D\x0ASECTION\x0D\x0A", "image/vnd.dxf"},
	{"eot", "\xbe\x45\x00\x00\xfa\x44\x00\x00\x02\x00\x02\x00\x04\x00\x00\x00\x02\x00\x00\x00\x00\x00\x00\x00\x00\x00\x01\x00\x90\x01\x00\x00\x00\x00\x4c\x50", "application/vnd.ms-fontobject"},
	{"eot v1", "\x00\x01\x00\x00\x00\x00\x00\x00\x00\x00\x01\x00\x04\x00\x00\x00\x02\x00\x00\x00\x00\x00\x00\x00\x00\x00\x01\x00\x90\x01\x00\x00\x00\x00\x4c\x50", "application/vnd.ms-fontobject"},
	{"eot v2.1", "\x40\x20\x00\x00\x80\x1f\x00\x00\x01\x00\x02\x00\x00\x00\x00\x00\x02\x00\x06\x03\x00\x00\x00\x00\x00\x00\x01\xc0\x90\x01\x00\x00\x00\x00\x4c\x50", "application/vnd.ms-fontobject"},
	{"epub", "\x50\x4B\x03\x04" + offset(26, "mimetypeapplication/epub+zip"), "application/epub+zip"},
	{"exe", "\x4D\x5A", "application/vnd.microsoft.portable-executable"},
	{"fdf", "%FDF", "application/vnd.fdf"},
	{"fits", "\x53\x49\x4d\x50\x4c\x45\x20\x20\x3d\x20\x20\x20\x20\x20\x20\x20\x20\x20\x20\x20\x20\x20\x20\x20\x20\x20\x20\x20\x20\x54", "application/fits"},
	{"flac", "\x66\x4C\x61\x43\x00\x00\x00\x22", "audio/flac"},
	{"flac streaminfo only", "\x66\x4C\x61\x43\x80\x00\x00\x22", "audio/flac"},
	{"flv", "\x46\x4C\x56\x01", "video/x-flv"},
	{"fm", "<MakerFile \x00", "application/vnd.framemaker"},
	{"fmdict", "<MakerDictionary \x00", "application/vnd.framemaker"},
	{"fmbook", "<BooKFilE \x00", "application/vnd.framemaker"},
	{"gbr", offset(20, "GIMP"), "image/x-gimp-gbr"},
	{"geojson", `{"type":"Feature"}`, "application/geo+json"},
	{"geojson with space", `{ "type" : "Feature" }`, "application/geo+json"},
	{"gltf1", `{"asset":{"version":"1.0"}}`, "model/gltf+json"},
	{"gltf2", `{"asset":{"version":"2.0"}}`, "model/gltf+json"},
	{"gif 87", "GIF87a", "image/gif"},
	{"gif 89", "GIF89a", "image/gif"},
	{"glb 1", "\x67\x6C\x54\x46\x02\x00\x00\x00", "model/gltf-binary"},
	{"glb 2", "\x67\x6C\x54\x46\x01\x00\x00\x00", "model/gltf-binary"},
	{"gml", `<?xml version="1.0"?><any xmlns:gml="http://www.opengis.net/gml">`, "application/gml+xml"},
	{"gml3.2", `<?xml version="1.0"?><any xmlns:gml="http://www.opengis.net/gml/3.2">`, "application/gml+xml"},
	{"gml3.3", `<?xml version="1.0"?><any xmlns:gml="http://www.opengis.net/gml/3.3/exr">`, "application/gml+xml"},
	{"gpx", `<?xml version="1.0"?><gpx xmlns="http://www.topografix.com/GPX/1/1">`, "application/gpx+xml"},
	{"grib1", "GRIB\x00\x00\x00\x01", "application/grib"},
	{"grib2", "GRIB\x00\x00\x00\x02", "application/grib"},
	{"gz", "\x1F\x8B", "application/gzip"},
	{"har", `{"log":{ "version": "1.2"}}`, "application/json"},
	{"hdr", "#?RADIANCE\n", "image/vnd.radiance"},
	{"heic", "\x00\x00\x00\x18ftypheic", "image/heic"},
	{"heix", "\x00\x00\x00\x18ftypheix", "image/heic"},
	{"heif mif1", "\x00\x00\x00\x18ftypmif1", "image/heif"},
	{"heif heim", "\x00\x00\x00\x18ftypheim", "image/heif"},
	{"heif heis", "\x00\x00\x00\x18ftypheis", "image/heif"},
	{"heif avic", "\x00\x00\x00\x18ftypavic", "image/heif"},
	{"html", `<HtMl><bOdY>blah blah blah</body></html>`, "text/html; charset=utf-8"},
	{"html empty", `<HTML></HTML>`, "text/html; charset=utf-8"},
	{"html just header", `   <!DOCTYPE HTML>...`, "text/html; charset=utf-8"},
	{"line ending before html", "\r\n<html>...", "text/html; charset=utf-8"},
	{
		"html with encoding",
		`<Html><Head><metA Http-EquiV="Content-Type" Content="text/html; charset=iso-8859-1">`,
		"text/html; charset=iso-8859-1",
	},
	{
		"html with upper case charset in content",
		`<HTML><HEAD><META HTTP-EQUIV="Content-Type" CONTENT="text/html; CHARSET=iso-8859-1">`,
		"text/html; charset=iso-8859-1",
	},
	{
		"html with metadata tag before meta charset",
		`<html><head><metadata></metadata><meta charset="iso-8859-1"></head></html>`,
		"text/html; charset=iso-8859-1",
	},
	{
		"html with charset and content attributes on meta",
		`<html><head><meta charset="iso-8859-1" content="text/html"></head></html>`,
		"text/html; charset=iso-8859-1",
	},
	{
		"html with comment prefix",
		`<!-- this comment should not affect --><html><head>`,
		"text/html; charset=utf-8",
	},
	{"ico 01", "\x00\x00\x01\x00", "image/x-icon"},
	{"ico 02", "\x00\x00\x02\x00", "image/x-icon"},
	{"ics", "BEGIN:VCALENDAR\n00", "text/calendar"},
	{"ics dos", "BEGIN:VCALENDAR\r\n00", "text/calendar"},
	{"inf os2", "HSP\x01\x9b\x00", "application/x-os2-inf"},
	{"hlp os2", "HSP\x10\x9b\x00", "application/x-os2-hlp"},
	{"txt iso88591", "\x0a\xe6\xf8\xe6\xf8\xe5\xe6\xf8\xe5\xe5\x0a", "text/plain; charset=iso-8859-1"},
	{"jar", fromDisk("jar.jar"), "application/java-archive"},
	{"jar executable", "PK\x03\x04\x00\x00\x00\x00\x01" + offset(0x15, "\xFE\xCA"), "application/java-archive"},
	{"jar in zip #639", fromDisk("jar_in_zip.zip"), "application/zip"},
	{"jp2", "\x00\x00\x00\x0c\x6a\x50\x20\x20\x0d\x0a\x87\x0a\x00\x00\x00\x14\x66\x74\x79\x70\x6a\x70\x32\x20", "image/jp2"},
	{"jpf", "\x00\x00\x00\x0c\x6a\x50\x20\x20\x0d\x0a\x87\x0a\x00\x00\x00\x1c\x66\x74\x79\x70\x6a\x70\x78\x20", "image/jpx"},
	{"jpg", "\xFF\xD8\xFF", "image/jpeg"},
	{"jpm", "\x00\x00\x00\x0c\x6a\x50\x20\x20\x0d\x0a\x87\x0a\x00\x00\x00\x14\x66\x74\x79\x70\x6a\x70\x6d\x20", "image/jpm"},
	{"jxl 1", "\xFF\x0A", "image/jxl"},
	{"jxl 2", "\x00\x00\x00\x0cJXL\x20\x0d\x0a\x87\x0a", "image/jxl"},
	{"jxr", "\x49\x49\xBC\x01", "image/jxr"},
	{"xpm", "\x2F\x2A\x20\x58\x50\x4D\x20\x2A\x2F", "image/x-xpixmap"},
	{"js", "#!/bin/node ", "text/javascript"},
	{"json", `{"a":"b", "c":[{"a":"b"},1,true,false,"abc"]}`, "application/json"},
	{"json multiple lines", `{"a":"b",
	"c":[{"a":"b"},
	1,true,false,
	"abc"]}`, "application/json"},
	{"json issue#239", "{\x0A\x09\x09\"key\":\"val\"}\x0A", "application/json"},
	// json.{int,float,string}.txt contain a single JSON value. They are valid JSON
	// documents but they should not be detected as application/json. This mimics
	// the behaviour of libmagic and seems the correct thing to do.
	{"json.int.txt", "1", "text/plain; charset=utf-8"},
	{"json.float.txt", "1.5", "text/plain; charset=utf-8"},
	{"json.string.txt", `"some string"`, "text/plain; charset=utf-8"},
	{"json nested array fails", `[[,]`, "text/plain; charset=utf-8"},
	{"json nested object fails", `{"a":{,"b":1}`, "text/plain; charset=utf-8"},
	{"json nested array in object fails", `{"a":[}`, "text/plain; charset=utf-8"},
	{"json unclosed array", `[`, "text/plain; charset=utf-8"},
	{"json unclosed object", `{`, "text/plain; charset=utf-8"},
	{"json array trailing comma", `[1,2,]`, "text/plain; charset=utf-8"},
	{"json object trailing comma", `{"a":1,}`, "text/plain; charset=utf-8"},
	{"json raw tab in string", "{\"a\":\"b\tc\"}", "text/plain; charset=utf-8"},
	{"json raw newline in string", "[\"a\nb\"]", "text/plain; charset=utf-8"},
	{"json escaped tab and newline in string", `{"a":"b\tc\nd"}`, "application/json"},
	{"ndjson trailing comma line", "{\"a\":1,}\n{\"a\":2}", "text/plain; charset=utf-8"},
	{"json number with leading zero", `[012]`, "text/plain; charset=utf-8"},
	{"json number without integer part", `{"a":.5}`, "text/plain; charset=utf-8"},
	{"json number without fraction digits", `[1.]`, "text/plain; charset=utf-8"},
	{"json number with exponent after dot", `[2.e3]`, "text/plain; charset=utf-8"},
	{"json numbers", `[0,-0,0.5,-1.25e+3,10E-2]`, "application/json"},
	{"kml 2.2", `<?xml version="1.0"?><kml xmlns="http://www.opengis.net/kml/2.2">`, "application/vnd.google-earth.kml+xml"},
	{"kml 2.0", `<?xml version="1.0"?><kml xmlns="http://earth.google.com/kml/2.0">`, "application/vnd.google-earth.kml+xml"},
	{"kml 2.1", `<?xml version="1.0"?><kml xmlns="http://earth.google.com/kml/2.1">`, "application/vnd.google-earth.kml+xml"},
	{"kml 2.2", `<?xml version="1.0"?><kml xmlns="http://earth.google.com/kml/2.2">`, "application/vnd.google-earth.kml+xml"},
	{"kmz", "\x50\x4b\x03\x04\x14\x00\x00\x00\x08\x00\xe6\x6c\x04\x5b\xfd\xf4\xf2\x45\x41\x00\x00\x00\x43\x00\x00\x00\x07\x00\x1c\x00doc.kml", "application/vnd.google-earth.kmz"},
	{"lit", "ITOLITLS", "application/x-ms-reader"},
	{"lotus1", "\x00\x00\x02\x00456\x00" + zeroes(13), "application/vnd.lotus-1-2-3"},
	{"lotus2", "\x00\x00\x1a\x00" + offset(16, "\x01"), "application/vnd.lotus-1-2-3"},
	{"lua", "#!/usr/bin/lua", "text/x-lua"},
	{"lua space", "#! /usr/bin/lua", "text/x-lua"},
	{"lz", "\x4c\x5a\x49\x50", "application/lzip"},
	{"arrow", "ARROW1\x00\x00\xff\xff\xff\xff", "application/vnd.apache.arrow.file"},
	{"arrow text prefix", "ARROW1 is a word", "text/plain; charset=utf-8"},
	{"lz4", "\x04\x22\x4d\x18\x68\x40", "application/x-lz4"},
	{"lz4 4MB blocks", "\x04\x22\x4d\x18\x60\x70", "application/x-lz4"},
	{"lz4 legacy v0.1-v0.9", "\x02\x21\x4c\x18", "application/x-lz4"},
	{"lz4 legacy v1.0-v1.3", "\x03\x21\x4c\x18", "application/x-lz4"},
	{"lz4 bad version", "\x04\x22\x4d\x18\x28\x40", "application/octet-stream"},
	{"lz4 reserved flg bit", "\x04\x22\x4d\x18\x6a\x40", "application/octet-stream"},
	{"lz4 reserved bd bits", "\x04\x22\x4d\x18\x68\x41", "application/octet-stream"},
	{"lz4 undefined block size", "\x04\x22\x4d\x18\x68\x30", "application/octet-stream"},
	{"lz4 without frame descriptor", "\x04\x22\x4d\x18", "application/octet-stream"},
	{"m3u", "#EXTM3U\n", "application/vnd.apple.mpegurl"},
	{"m4a", "\x00\x00\x00\x18ftypM4A ", "audio/x-m4a"},
	{"audio mp4 F4A", "\x00\x00\x00\x18ftypF4A ", "audio/mp4"},
	{"audio mp4 F4B", "\x00\x00\x00\x18ftypF4B ", "audio/mp4"},
	{"audio mp4 M4B", "\x00\x00\x00\x18ftypM4B ", "audio/mp4"},
	{"audio mp4 M4P", "\x00\x00\x00\x18ftypM4P ", "audio/mp4"},
	{"audio mp4 MSNV", "\x00\x00\x00\x18ftypMSNV", "audio/mp4"},
	{"audio mp4 NDAS", "\x00\x00\x00\x18ftypNDAS", "audio/mp4"},
	{"lnk", "\x4C\x00\x00\x00\x01\x14\x02\x00", "application/x-ms-shortcut"},
	{"mdb", offset(4, "Standard Jet DB"), "application/x-msaccess"},
	{"midi", "\x4D\x54\x68\x64", "audio/midi"},
	{"mkv", "\x1a\x45\xdf\xa3\x01\x00\x00\x00\x00\x00\x00\x23\x42\x86\x81\x01\x42\xf7\x81\x01\x42\xf2\x81\x04\x42\xf3\x81\x08\x42\x82\x88\x6d\x61\x74\x72\x6f\x73\x6b\x61", "video/matroska"},
	{"mobi", offset(60, "BOOKMOBI"), "application/x-mobipocket-ebook"},
	{"mov", "\x00\x00\x00\x14\x66\x74\x79\x70\x71\x74\x20\x20", "video/quicktime"},
	{"mp3", "ID3\x04\x00\x00\x00\x00\x00\x01", "audio/mpeg"},
	{"mp3 v1 notag", "\xff\xfb\xc8\x00", "audio/mpeg"},
	{"mp3 v2.5 notag", "\xff\xe3\x18\xc4", "audio/mpeg"},
	{"mp3 v2 notag", "\xff\xf3\x82\xc4", "audio/mpeg"},
	{"mp4 1", "\x00\x00\x00\x18ftyp0000", "video/mp4"},
	{"mpc", "MPCK", "audio/musepack"},
	{"mpeg", "\x00\x00\x01\xba", "video/mpeg"},
	{"mqv", "\x00\x00\x00\x18ftypmqt ", "video/quicktime"},
	{"mrc", "00057     2200037   4500245001900000\x1e", "application/marc"},
	{"ndjson", `{"key":"val"}` + "\n" + `{"key":"val"}`, "application/x-ndjson"},
	{"ndjson spaces", `{ "key" : "val" }` + "\n" + ` { "key" : "val" }`, "application/x-ndjson"},
	{
		"ndjson with before&after lines",
		`
		{"key":"val"}
		{"key":"val"}
`,
		"application/x-ndjson",
	},
	{
		"empty lines should not be counted for ndjson",
		`
		{"key":"val"}
`,
		"application/json",
	},
	{
		"a json spread on multiple lines is not ndjson",
		`{"key"
		:"val"}`,
		"application/json",
	},
	{
		"a json object spread on multiple lines second line valid json", // #803
		`{"key":
		"val"`, // Notice how this line is a valid json value (a string)
		"text/plain; charset=utf-8",
	},
	{
		"a json array spread on multiple lines second line valid json", // #803
		`{"key":
		"val"`,
		"text/plain; charset=utf-8",
	},
	{"ndjson with an unclosed object line", "{\n{}", "text/plain; charset=utf-8"},
	{"ndjson with an incomplete last line", "{\"a\":1}\n{\"b\":", "text/plain; charset=utf-8"},
	{"ndjson with a whitespace last line", "{}\n{}\n \t", "application/x-ndjson"},
	{"nes", "NES\x1a", "application/vnd.nintendo.snes.rom"},
	{"elfobject", "\x7fELF\x02\x01\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x01\x00", "application/x-object"},
	{"odf", "PK\x03\x04\x14\x00\x00\x08\x00\x00\xb1Z\xa8N\x07\x8a\xa8[*\x00\x00\x00*\x00\x00\x00\x08\x00\x00\x00mimetypeapplication/vnd.oasis.opendocument.formula", "application/vnd.oasis.opendocument.formula"},
	{"sxc", "PK\x03\x04\x14\x00\x00\x08\x00\x00\xbb\x03\x5eGE\xbc\x13\x94\x1c\x00\x00\x00\x1c\x00\x00\x00\x08\x00\x00\x00mimetypeapplication/vnd.sun.xml.calc", "application/vnd.sun.xml.calc"},
	{"odg", "PK\x03\x04\x14\x00\x00\x08\x00\x00\xcbY\xa8N\x9f\x03.\xc4\x2b\x00\x00\x00\x2b\x00\x00\x00\x08\x00\x00\x00mimetypeapplication/vnd.oasis.opendocument.graphics", "application/vnd.oasis.opendocument.graphics"},
	{"odp", "PK\x03\x04\x14\x00\x00\x08\x00\x00\xbdX\xa8N3&\xac\xa8/\x00\x00\x00/\x00\x00\x00\x08\x00\x00\x00mimetypeapplication/vnd.oasis.opendocument.presentation", "application/vnd.oasis.opendocument.presentation"},
	{"ods", "PK\x03\x04\x14\x00\x00\x08\x00\x00\x14V\xa8N\x85l9\x8a.\x00\x00\x00.\x00\x00\x00\x08\x00\x00\x00mimetypeapplication/vnd.oasis.opendocument.spreadsheet", "application/vnd.oasis.opendocument.spreadsheet"},
	{"odt", "PK\x03\x04\x14\x00\x00\x08\x00\x00\xbbP\xa8N\x5e\xc62\n'\x00\x00\x00'\x00\x00\x00\x08\x00\x00\x00mimetypeapplication/vnd.oasis.opendocument.text", "application/vnd.oasis.opendocument.text"},
	{"ogg", "OggS\x00\x02\x00\x00\x00\x00\x00\x00\x00\x00\xce\xc6AI\x00\x00\x00\x00py\xf3\x3d\x01\x1e\x01vorbis\x00\x00", "audio/ogg"},
	{"ogg", "OggS\x00\x02\x00\x00\x00\x00\x00\x00\x00\x00\x80\xbc\x81_\x00\x00\x00\x00\xd0\xfbP\x84\x01@fishead\x00\x03", "video/ogg"},
	{"ogg spx oga", "OggS\x00\x02\x00\x00\x00\x00\x00\x00\x00\x00\xc7w\xaa\x15\x00\x00\x00\x00V&\x88\x89\x01PSpeex   1", "audio/ogg"},
	{"one", "\xe4\x52\x5c\x7b\x8c\xd8\xa7\x4d\xae\xb1\x53\x78\xd0\x29\x96\xd3", "application/onenote"},
	{"otf", "OTTO\x00\x0c\x00\x80\x00\x03\x00\x40\x43\x46\x46 " + zeroes(36), "font/otf"},
	{"otf cff2", "OTTO\x00\x0c\x00\x80\x00\x03\x00\x40CFF2" + zeroes(36), "font/otf"},
	{"otf base then cff2", "OTTO\x00\x0c\x00\x80\x00\x03\x00\x40BASE" + zeroes(12) + "CFF2" + zeroes(36), "font/otf"},
	{"otg", "PK\x03\x04\x14\x00\x00\x08\x00\x00\xd1Y\xa8N\xdf%\xad\xe94\x00\x00\x004\x00\x00\x00\x08\x00\x00\x00mimetypeapplication/vnd.oasis.opendocument.graphics-template", "application/vnd.oasis.opendocument.graphics-template"},
	{"otp", "PK\x03\x04\x14\x00\x00\x08\x00\x00\xc4X\xa8N\xef\n\x14:8\x00\x00\x008\x00\x00\x00\x08\x00\x00\x00mimetypeapplication/vnd.oasis.opendocument.presentation-template", "application/vnd.oasis.opendocument.presentation-template"},
	{"ots", "PK\x03\x04\x14\x00\x00\x08\x00\x00\x1bV\xa8N{\x96\xa3N7\x00\x00\x007\x00\x00\x00\x08\x00\x00\x00mimetypeapplication/vnd.oasis.opendocument.spreadsheet-template", "application/vnd.oasis.opendocument.spreadsheet-template"},
	{"ott", "PK\x03\x04\x14\x00\x00\x08\x00\x00\xcfP\xa8N\xe4\x11\x92)0\x00\x00\x000\x00\x00\x00\x08\x00\x00\x00mimetypeapplication/vnd.oasis.opendocument.text-template", "application/vnd.oasis.opendocument.text-template"},
	{"odc", "PK\x03\x04\x14\x00\x00\x08\x00\x00zp2R\xab\xb8\xb2l(\x00\x00\x00(\x00\x00\x00\x08\x00\x00\x00mimetypeapplication/vnd.oasis.opendocument.chart", "application/vnd.oasis.opendocument.chart"},
	{"owl", `<?xml version="1.0"?><Ontology xmlns="http://www.w3.org/2002/07/owl#">`, "application/owl+xml"},
	{"pat", "\x00\x00\x00\x1c\x00\x00\x00\x01\x00\x00\x00\x01\x00\x00\x00\x01\x00\x00\x00\x03GPAT", "image/x-gimp-pat"},
	{"pcap", "\xd4\xc3\xb2\xa1", "application/vnd.tcpdump.pcap"},
	{"pdf", "%PDF-", "application/pdf"},
	{"php", "#!/usr/bin/env php", "text/x-php"},
	{"pl", "#!/usr/bin/perl", "text/x-perl"},
	{"png", "\x89PNG\x0d\x0a\x1a\x0a", "image/png"},
	{"pptx", fromDisk("pptx.pptx"), "application/vnd.openxmlformats-officedocument.presentationml.presentation"},
	{"pbm", "P1\n# comment\n\n6 10", "image/x-portable-bitmap"},
	{"pgm", "P2\n# comment\n\n6 10", "image/x-portable-graymap"},
	{"ppm", "P3\n# comment\n\n6 10", "image/x-portable-pixmap"},
	{"pbm crlf", "P1\r\n2 2\r\n0 1\r\n1 0\r\n", "image/x-portable-bitmap"},
	{"pgm header on one line", "P2 2 1 255\n0 255\n", "image/x-portable-graymap"},
	{"pgm tab after magic", "P2\t2 1\n255\n0 255\n", "image/x-portable-graymap"},
	{"ppm crlf", "P3\r\n# comment\r\n2 1\r\n255\r\n255 0 0 0 255 0\r\n", "image/x-portable-pixmap"},
	{"ppm header on one line", "P3 2 1 255\n255 0 0 0 255 0\n", "image/x-portable-pixmap"},
	{"ppm no whitespace after magic", "P32 1 255\n", "text/plain; charset=utf-8"},
	{
		"pam",
		`P7
WIDTH 4
HEIGHT 2
DEPTH 4
MAXVAL 255
TUPLTYPE RGB_ALPHA
ENDHDR`,
		"image/x-portable-arbitrarymap",
	},
	{"ps", "%!PS-Adobe-", "application/postscript"},
	{"psd", "8BPS", "image/vnd.adobe.photoshop"},
	{"p7s_pem", "-----BEGIN PKCS7", "application/pkcs7-signature"},
	{"p7s_der", "\x30\x82\x01\x26\x06\x09\x2a\x86\x48\x86\xf7\x0d\x01\x07\x02\xa0\x82\x01\x17\x30", "application/pkcs7-signature"},
	{"p12", "\x30\x82\x09\xe7\x02\x01\x03\x30\x82\x09\x95\x06\x09\x2a\x86\x48\x86\xf7\x0d\x01\x07\x01\xa0\x82\x09\x86", "application/pkcs12"},
	{"p12 public key integrity", "\x30\x82\x04\x24\x02\x01\x03\x30\x82\x03\xd2\x06\x09\x2a\x86\x48\x86\xf7\x0d\x01\x07\x02\xa0\x82\x03\xc3", "application/pkcs12"},
	{"p12 without version", "\x30\x82\x09\xe7\x30\x82\x09\x95\x06\x09\x2a\x86\x48\x86\xf7\x0d\x01\x07\x01", "application/octet-stream"},
	{"py", "#!/usr/bin/python", "text/x-python"},
	{"py3", "#!/usr/bin/env python3", "text/x-python"},
	{"py3 with code", "#!/usr/bin/env -S python3\nprint(1)", "text/x-python"},
	{"pyc 1.0", "\x02\x09\x99\x00\x00\x00\x00\x00", "application/x-bytecode.python"},
	{"pyc 3.7", "\x3f\x0d\x0d\x0a\x00\x00\x00\x00", "application/x-bytecode.python"},
	{"pyc pypy3.7", "\xf0\x00\x0d\x0a\x00\x00\x00\x00", "application/x-bytecode.python"},
	{"pyc >3.14", "\x00\x0e\x0d\x0a\x00\x00\x00\x00", "application/x-bytecode.python"},
	{"qcp", "RIFF\xc0\xcf\x00\x00QLCMf", "audio/qcelp"},
	{"rar", "Rar!\x1a\x07\x01\x00", "application/vnd.rar"},
	{"rfc822", "Cc: cc@mail.com\nTo: to@mail.com", "message/rfc822"},
	{"rfc822 case insensitive", "Cc: cc@mail.com\nDeLiVeReD-To: to@mail.com", "message/rfc822"},
	{"rb", "#!/usr/local/bin/ruby", "text/x-ruby"},
	{"rmvb", ".RMF", "application/vnd.rn-realmedia-vbr"},
	{"rpm", "\xed\xab\xee\xdb", "application/x-rpm"},
	{"rss", "\x3c\x3f\x78\x6d\x6c\x20\x76\x65\x72\x73\x69\x6f\x6e\x3d\x22\x31\x2e\x30\x22\x20\x65\x6e\x63\x6f\x64\x69\x6e\x67\x3d\x22\x55\x54\x46\x2d\x38\x22\x3f\x3e\x0a\x3c\x72\x73\x73", "application/rss+xml"},
	{"rtf", "{\\rtf1", "text/rtf"},
	{"urtf", "{\\urtf", "text/rtf"},
	{"rtf invalid version \\", "{\\rtf\\", "text/plain; charset=utf-8"},
	{"rtf invalid version 0xab", "{\\rtf\xab", "text/plain; charset=iso-8859-1"},
	{"sh", "#!/bin/sh", "text/x-shellscript"},
	{"shp", fromDisk("shp.shp"), "application/vnd.shp"},
	{"shx", "\x00\x00\x27\x0a", "application/vnd.shx"},
	{"so", "\x7fELF\x02\x01\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x03\x00", "application/x-sharedlib"},
	{"sqlite", "SQLite format 3\x00", "application/vnd.sqlite3"},
	{"srt", "1\n00:02:16,612 --\x3e 00:02:19,376\nS", "application/x-subrip"},
	{"srt utf8 bom", "\xEF\xBB\xBF1\r\n00:02:16,612 --\x3e 00:02:19,376\r\nS", "application/x-subrip"},
	{"svg no xml header", `<svg xmlns="http://www.w3.org/2000/svg"`, "image/svg+xml"},
	{
		"svg xml header",
		`
<?xml version="1.0" encoding="UTF-8" standalone="no"?>
<svg width="391" height="391" viewBox="-70.5 -70.5 391 391" xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">
    <rect fill="#fff" stroke="#000" x="-70" y="-70" width="390" height="390"/>
</svg>
`,
		"image/svg+xml",
	},
	{
		"svg with comment prefix",
		`<!-- this comment should not affect --><svg xmlns="http://www.w3.org/2000/svg"`,
		"image/svg+xml",
	},
	{"svg no xml header utf8 bom", "\xEF\xBB\xBF" + `<svg xmlns="http://www.w3.org/2000/svg"`, "image/svg+xml"},
	{"svg xml header utf8 bom", "\xEF\xBB\xBF" + `<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg">`, "image/svg+xml"},
	{
		"svg doctype",
		`<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd">
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1">`,
		"image/svg+xml",
	},
	{
		"svg doctype with internal subset",
		`<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1 Tiny//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11-tiny.dtd" [
  <!ENTITY shape "<path d='M0,0 L1,1'/>">
]>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1">`,
		"image/svg+xml",
	},
	{"swf", "CWS", "application/x-shockwave-flash"},
	{"tar", fromDisk("tar.tar"), "application/x-tar"},
	{"tcl", "#!/usr/bin/tcl", "text/x-tcl"},
	{"tcx", `<?xml version="1.0"?><TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">`, "application/vnd.garmin.tcx+xml"},
	{"tiff", "II*\x00", "image/tiff"},
	{"tsv", "a\t\"b\"\tc\n1\t2\t3", "text/tab-separated-values"},
	{"ttc", "ttcf\x00\x01\x00\x00", "font/collection"},
	{"ttf", "\x00\x01\x00\x00\x00\x0f\x00\x80\x00\x03\x00\x70\x4f\x53\x2f\x32", "font/ttf"},
	{"ttf fontforge", "\x00\x01\x00\x00\x00\x13\x01\x00\x00\x04\x00\x30FFTM", "font/ttf"},
	{"tzfile", fromDisk("tzfile"), "application/tzif"},
	{"utf16bebom txt", "\xfe\xff\x00\x74\x00\x68\x00\x69\x00\x73", "text/plain; charset=utf-16be"},
	{"utf16lebom txt", "\xff\xfe\x74\x00\x68\x00\x69\x00\x73\x00", "text/plain; charset=utf-16le"},
	{"utf32bebom txt", "\x00\x00\xfe\xff\x00\x00\x00\x74\x00\x00\x00\x68\x00\x00\x00\x69\x00\x00\x00\x73", "text/plain; charset=utf-32be"},
	{"utf32lebom txt", "\xff\xfe\x00\x00\x74\x00\x00\x00\x68\x00\x00\x00\x69\x00\x00\x00\x73\x00\x00\x00", "text/plain; charset=utf-32le"},
	{"utf8 txt", fromDisk("utf8.txt"), "text/plain; charset=utf-8"},
	{"utf8ctrlchars", "\xef\xbf\xbd\xef\xbf\xbd\xef\xbf\xbd\xef\xbf\xbd\xef\xbf\xbd\x10", "application/octet-stream"},
	{"vcf", "BEGIN:VCARD\nV", "text/vcard"},
	{"vcf dos", "BEGIN:VCARD\r\nV", "text/vcard"},
	{"visio", "\x50\x4b\x03\x04\x14\x00\x00\x00\x00\x00\x83\x93\x11\x5b\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x06\x00\x20\x00visio/", "application/vnd.ms-visio.drawing.main+xml"},
	{"voc", "Creative Voice File", "audio/x-unknown"},
	{"vtt", "WEBVTT", "text/vtt"},
	{"warc", "WARC/1.1", "application/warc"},
	{"wasm", "\x00asm", "application/wasm"},
	{"wav", "RIFF\xba\xa5\x04\x00WAVEf", "audio/wav"},
	{"webm", "\x1aE\xdf\xa3\x01\x00\x00\x00\x00\x00\x00\x1fB\x86\x81\x01B\xf7\x81\x01B\xf2\x81\x04B\xf3\x81\x08B\x82\x84webm", "video/webm"},
	{"webp", "RIFFhv\x00\x00WEBPV", "image/webp"},
	{"woff", "wOFF", "font/woff"},
	{"woff2", "wOF2", "font/woff2"},
	{"wpd", "\xffWPC____\x01\x0a", "application/vnd.wordperfect"},
	{"x3d", `<?xml version="1.0"?><X3D xmlns:xsd="http://www.w3.org/2001/XMLSchema-instance">`, "model/x3d+xml"},
	{"xar", "xar!", "application/x-xar"},
	{"xcf", "gimp xcf", "image/x-xcf"},
	{"xfdf", `<?xml version="1.0"?><xfdf xmlns="http://ns.adobe.com/xfdf/">`, "application/vnd.adobe.xfdf"},
	{"xhtml1", `<?xml version="1.0"?><!DOCTYPE html`, "application/xhtml+xml"},
	{"xhtml2", `<?xml version="1.0"?><HtMl 	XMLNS=`, "application/xhtml+xml"},
	{"xlf", `<?xml version="1.0"?><xliff xmlns="urn:oasis:names:tc:xliff:document:1.2">`, "application/x-xliff+xml"},
	{"xlsx", fromDisk("xlsx.xlsx"), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
	{"xml", "<?xml ", "text/xml; charset=utf-8"},
	{"xml withbr", "\x0D\x0A<?xml ", "text/xml; charset=utf-8"},
	{"xml utf16lebom", "\xff\xfe<\x00?\x00x\x00m\x00l\x00 \x00", "text/xml; charset=utf-16le"},
	{"xml utf16bebom", "\xfe\xff\x00<\x00?\x00x\x00m\x00l\x00 ", "text/xml; charset=utf-16be"},
	{"xz", "\xfd7zXZ\x00", "application/x-xz"},
	{"zip", "PK\x03\x04", "application/zip"},
	// The word Hi compressed with zlib: echo Hi | pigz -z | od -A n -t x1
	{"zlib", "\x78\x5e\xf3\xc8\xe4\x02\x00\x01\xb7\x00\xbc", "application/zlib"},
	{"zst", "(\xb5/\xfd", "application/zstd"},
	{"zst skippable frame", "\x50\x2A\x4D\x18", "application/zstd"},
	{"gedcom", "0 HEAD\r\n1 GEDC\r\n2 VERS 5.5.5\r\n2 FORM LINEAGE-LINKED", "text/vnd.familysearch.gedcom"},
}

func TestDetect(t *testing.T) {
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			if mtype := Detect([]byte(tc.data)); mtype.String() != tc.expectedMIME {
				t.Errorf("Detect: Expected: %s != Detected: %s", tc.expectedMIME, mtype.String())
			}
			if mtype, err := DetectReader(strings.NewReader(tc.data)); err != nil {
				t.Errorf("DetectReader: unexpected error: %s", err)
			} else if mtype.String() != tc.expectedMIME {
				t.Errorf("DetectReader: Expected: %s != Detected: %s", tc.expectedMIME, mtype.String())
			}
		})
	}
}

func TestDetectWonkyReaders(t *testing.T) {
	wonkyReaders := map[string]func(io.Reader) io.Reader{
		"DataErrReader": iotest.DataErrReader,
		"HalfReader":    iotest.HalfReader,
		"OneByteReader": iotest.OneByteReader,
	}

	data := []byte(`
<!DOCTYPE html>
<html lang="en">
  <head>
  <meta charset="utf-8">
  </head>

  <body>
  </body>
</html>`)

	for name, reader := range wonkyReaders {
		t.Run(name, func(t *testing.T) {
			wr := reader(bytes.NewReader(data))
			if mtype, err := DetectReader(wr); err != nil {
				t.Errorf("Unexpected error: %s", err)
			} else if expect := "text/html; charset=utf-8"; mtype.String() != expect {
				t.Errorf("Expected: %s != Detected: %s", expect, mtype.String())
			}
		})
	}
}

// This test generates the doc file containing the table with the supported MIMEs.
func TestGenerateSupportedFormats(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	f, err := os.Create("supported_mimes.md")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	nodes := root.flatten()
	header := fmt.Sprintf(`## %d Supported MIME types
This file is automatically generated when running tests. Do not edit manually.

Extension | MIME type <br> Aliases | Hierarchy
--------- | ---------------------- | ---------
`, len(nodes))

	if _, err := f.WriteString(header); err != nil {
		t.Fatal(err)
	}
	for _, n := range nodes {
		ext := n.extension
		if ext == "" {
			ext = "n/a"
		}

		mimeColum := fmt.Sprintf("**%s**", n.mime)
		if len(n.aliases) > 0 {
			mimeColum = fmt.Sprintf("**%s** <br> %s", n.mime, strings.Join(n.aliases, ", "))
		}
		str := fmt.Sprintf("**%s** | %s | %s\n", ext, mimeColum, n.hierarchy())
		if _, err := f.WriteString(str); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEqualsAny(t *testing.T) {
	type ss []string
	testCases := []struct {
		m1  string
		m2  ss
		res bool
	}{
		{"foo/bar", ss{"foo/bar"}, true},
		{"  foo/bar", ss{"foo/bar	"}, true}, // whitespace
		{"  foo/bar", ss{"foo/BAR	"}, true}, // case
		{"  foo/bar", ss{"foo/baz"}, false},
		{";charset=utf-8", ss{""}, true},
		{"", ss{"", "foo/bar"}, true},
		{"foo/bar", ss{""}, false},
		{"foo/bar", nil, false},
	}
	for _, tc := range testCases {
		if EqualsAny(tc.m1, tc.m2...) != tc.res {
			t.Errorf("Equality test failed for %+v", tc)
		}
	}
}

func TestFaultyInput(t *testing.T) {
	inexistent := "inexistent.file"
	if mtype, err := DetectFile(inexistent); err == nil {
		t.Errorf("%s should not match successfully", inexistent)
	} else if mtype.String() != "application/octet-stream" {
		t.Errorf("inexistent.file expected application/octet-stream, got %s", mtype)
	}

	f, _ := os.Open(inexistent)
	if mtype, err := DetectReader(f); err == nil {
		t.Errorf("%s reader should not match successfully", inexistent)
	} else if mtype.String() != "application/octet-stream" {
		t.Errorf("inexistent.file reader expected application/octet-stream, got %s", mtype)
	}
}

func TestHierarchy(t *testing.T) {
	detectedMIME := Detect([]byte("<html></html>"))
	expected := []string{
		"text/html; charset=utf-8",
		"text/plain",
		"application/octet-stream",
	}

	got := []string{}
	for mtype := detectedMIME; mtype != nil; mtype = mtype.Parent() {
		got = append(got, mtype.String())
	}
	if le, lg := len(expected), len(got); le != lg {
		t.Fatalf("hierarchy len error; expected: %d, got: %d", le, lg)
	}

	for i := range expected {
		if expected[i] != got[i] {
			t.Fatalf("hierarchy error; expected: %s, got: %s", expected, got)
		}
	}
}

func TestConcurrent(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	wg := sync.WaitGroup{}
	wg.Add(4)

	n := uint32(1000)
	Extend(func([]byte, uint32) bool { return false }, "e", ".e")
	go func() {
		for i := uint32(0); i < n; i++ {
			Detect([]byte("text content"))
		}
		wg.Done()
	}()
	go func() {
		for i := uint32(0); i < n; i++ {
			SetLimit(5000 + i)
		}
		wg.Done()
	}()
	go func() {
		for i := uint32(0); i < n; i++ {
			Lookup("text/plain")
		}
		wg.Done()
	}()
	go func() {
		for i := uint32(0); i < n; i++ {
			Lookup("e").Extend(func([]byte, uint32) bool { return false }, "e", ".e")
		}
		wg.Done()
	}()

	wg.Wait()
	// Reset to the original limit and MIME tree structure for benchmarks.
	SetLimit(defaultLimit)
	root.children = root.children[1:]
}

// For #162.
func TestEmptyInput(t *testing.T) {
	mtype, err := DetectReader(bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("empty reader err; expected: nil, got: %s", err)
	}
	plain := "text/plain"
	if !mtype.Is(plain) {
		t.Fatalf("empty reader detection; expected: %s, got: %s", plain, mtype)
	}
	mtype = Detect(nil)
	if !mtype.Is(plain) {
		t.Fatalf("empty bytes slice detection; expected: %s, got: %s", plain, mtype)
	}
	SetLimit(0)
	mtype, err = DetectReader(bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("0 limіt, empty reader err; expected: nil, got: %s", err)
	}
	if !mtype.Is(plain) {
		t.Fatalf("0 limit, empty reader detection; expected: %s, got: %s", plain, mtype)
	}
	SetLimit(defaultLimit)
}

// benchGroups names the testcases detected together in one benchmark op.
// Grouping makes each op take microseconds, so the results are not skewed
// by code alignment changes like they are for single nanosecond detectors.
var benchGroups = []struct {
	name  string
	cases []string
}{{
	"binary", []string{
		"7z", "apng", "avi", "avif", "bmp\x30", "deb", "exe", "gif 87", "gz", "mp3",
		"mp4 1", "pdf", "png", "psd", "so", "wav", "webm", "webp", "zst",
	},
}, {
	"text", []string{
		"csv", "html", "json", "svg no xml header", "svg xml header", "tsv",
		"utf8 txt", "xml",
	},
}, {
	"archive_office", []string{
		"cdf-doc", "cdf-doc-cyrillic-xls-heuristic", "cdf-msi", "cdf-ppt", "docx",
		"epub", "jar", "pptx", "tar", "xlsx", "zip",
	},
}}

func randomData(b *testing.B) []byte {
	b.Helper()
	data := make([]byte, defaultLimit)
	if _, err := rand.New(rand.NewSource(0)).Read(data); err != nil {
		b.Fatal(err)
	}
	return data
}

func BenchmarkDetect(b *testing.B) {
	byName := make(map[string][]byte, len(testcases))
	for _, tc := range testcases {
		byName[tc.name] = []byte(tc.data)
	}
	for _, g := range benchGroups {
		datas := make([][]byte, 0, len(g.cases))
		for _, name := range g.cases {
			d, ok := byName[name]
			if !ok {
				b.Fatalf("benchmark testcase %q not found", name)
			}
			datas = append(datas, d)
		}
		b.Run(g.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for _, d := range datas {
					Detect(d)
				}
			}
		})
	}
	// Random data matches no format, so it is the worst case: the whole tree is walked.
	randData := randomData(b)
	b.Run("random", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			Detect(randData)
		}
	})
}

func BenchmarkAllTogether(b *testing.B) {
	randData := randomData(b)
	datas := make([][]byte, 0, len(testcases))
	for _, tc := range testcases {
		datas = append(datas, []byte(tc.data))
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, d := range datas {
			Detect(d)
			Detect(randData)
		}
	}
}

// Check there are no panics for nil inputs and for truncated inputs.
func TestIndexOutOfRangePanic(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	nodes := root.flatten()
	testAtEachIndex := func(t *testing.T, in []byte) {
		t.Helper()
		for _, n := range nodes {
			for i := 0; i < len(in); i++ {
				n.detector(in[:i], 1<<10)
			}
		}
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			testAtEachIndex(t, []byte(tc.data))
		})
	}
}

// MIME type equality ignores any optional MIME parameters, so, in order to not
// parse each alias when testing for equality, we must ensure they are
// registered with no parameters.
func TestMIMEFormat(t *testing.T) {
	// Conventially, media types should be lower case, but exceptions exists.
	// However, when testing equality, their lower case values should be used,
	// regardless if they originally are lower or upper case.
	// Up until now, all media types we registered have been lower case and
	// without optional params. That helps to keep MIME.Is function simple.
	// But, in the case we will add a MIME breaking the rule, we should know.
	// That's the purpose of this test.
	testNormalised := func(ms []string) {
		for _, m := range ms {
			normalised, _, err := mime.ParseMediaType(m)
			if err != nil {
				t.Errorf("error parsing %s: %s", m, err)
			}
			if m != normalised {
				t.Errorf("registered MIME should be normalised: %s", m)
			}
		}
	}
	for _, n := range root.flatten() {
		// All extensions must be dot prefixed so they are compatible
		// with the stdlib mime package.
		if n.Extension() != "" && !strings.HasPrefix(n.Extension(), ".") {
			t.Errorf("extension %s should be dot prefixed", n.Extension())
		}

		testNormalised(append(n.aliases, n.String()))
	}
}

func TestLookup(t *testing.T) {
	data := []struct {
		mime string
		m    *MIME
	}{
		{root.mime, root},
		{zip.mime, zip},
		{zip.aliases[0], zip},
		{xlsx.mime, xlsx},
	}

	for _, tt := range data {
		t.Run(fmt.Sprintf("lookup %s", tt.mime), func(t *testing.T) {
			if m := Lookup(tt.mime); m != tt.m {
				t.Fatalf("failed to lookup: %s", tt.mime)
			}
		})
	}
}

func TestIs(t *testing.T) {
	tcases := []struct {
		name     string
		m        *MIME
		n        string
		expected bool
	}{{
		name: "mime matches",
		m: &MIME{
			mime:      "text/xml",
			aliases:   []string{"application/xml"},
			extension: ".xml",
		},
		n:        "text/xml",
		expected: true,
	}, {
		name: "alias matches",
		m: &MIME{
			mime:      "text/xml",
			aliases:   []string{"application/xml"},
			extension: ".xml",
		},
		n:        "application/xml",
		expected: true,
	}, {
		name: "mime matches because both m.mime and n are converted to lower case",
		m: &MIME{
			mime:      "Text/xml",
			aliases:   []string{"application/xml"},
			extension: ".xml",
		},
		n:        "tEXT/XML",
		expected: true,
	}, {
		name: "alias matches because n is converted to lower case",
		m: &MIME{
			mime:      "text/xml",
			aliases:   []string{"application/xml"},
			extension: ".xml",
		},
		n:        "Application/xml",
		expected: true,
	}, {
		name: "alias does not match because aliases are not converted to lower case",
		m: &MIME{
			mime:      "text/xml",
			aliases:   []string{"Application/xml"},
			extension: ".xml",
		},
		n:        "Application/xml",
		expected: false,
	}, {
		name: "empty string does not match anything",
		m: &MIME{
			mime:      "text/xml",
			aliases:   []string{"application/xml"},
			extension: ".xml",
		},
		n:        "",
		expected: false,
	}}

	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.m.Is(tc.n)
			if got != tc.expected {
				t.Errorf("expected: %t, got: %t", tc.expected, got)
			}
		})
	}
}

func TestExtend(t *testing.T) {
	data := []struct {
		mime   string
		ext    string
		parent *MIME
	}{
		{"foo", ".foo", nil},
		{"bar", ".bar", root},
		{"baz", ".baz", zip},
		{" UperCaseWithWhiteSpace/a+B; key=val   ", ".upercase", nil},
	}

	for _, tt := range data {
		t.Run(fmt.Sprintf("extending to %s", tt.mime), func(t *testing.T) {
			extend := Extend
			if tt.parent != nil {
				extend = tt.parent.Extend
			} else {
				tt.parent = root
			}

			extend(func(raw []byte, limit uint32) bool { return false }, tt.mime, tt.ext)
			m := Lookup(tt.mime)
			if m == nil {
				t.Fatalf("mime %s not found", tt.mime)
			}
			if m.parent != tt.parent {
				t.Fatalf("mime %s has wrong parent: want %s, got %s", tt.mime, tt.parent.mime, m.parent.mime)
			}
			// Revert the Extend to restore previous MIME tree structure.
			tt.parent.children = tt.parent.children[1:]
		})
	}
}

// Because of the random nature of fuzzing I don't think there is a way to test
// the correctness of the Detect results. Still there is value in fuzzing in
// search for panics.
func FuzzMimetype(f *testing.F) {
	for _, tc := range testcases {
		f.Add([]byte(tc.data), true)
	}
	// First node is root. Remove it because it matches any input.
	detectors := root.flatten()[1:]
	f.Fuzz(func(t *testing.T, data []byte, truncate bool) {
		matched := false
		limit := uint32(0)
		if truncate {
			limit = uint32(len(data)) //nolint:gosec
		}
		for _, d := range detectors {
			if d.detector(data, limit) {
				matched = true
			}
		}
		if !matched {
			t.Skip()
		}
	})
}

// For #680.
func TestInputIsNotMutated(t *testing.T) {
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			passedBytes := []byte(tc.data)
			Detect(passedBytes)

			if pbs := string(passedBytes); pbs != tc.data {
				t.Errorf("input should not be mutated; before: %s, after: %s", tc.data, pbs)
			}
		})
	}
}

// For #744
func TestNDJSONCutOnSecondLine(t *testing.T) {
	data := []byte(`{"key": "this json line has 43 characters"}
{"key": "this json line has 43 characters"}`)
	SetLimit(uint32(len(data))) //nolint:gosec
	mtype := Detect(data)
	if !mtype.Is("application/x-ndjson") {
		t.Errorf("expected nd-json two lines of JSON; got: %s", mtype)
	}

	SetLimit(43 + 43/2)
	mtype = Detect(data)
	if !mtype.Is("application/x-ndjson") {
		t.Errorf("expected nd-json for one and a half lines of JSON; got: %s", mtype)
	}
	SetLimit(defaultLimit)
}

// offset prepends n nul bytes to s.
func offset(n int, s string) string {
	return zeroes(n) + s
}

// zeroes returns a string of n 0x00 bytes.
func zeroes(n int) string {
	return string(make([]byte, n))
}
func fromDisk(path string) string {
	data, err := os.ReadFile("testdata/" + path)
	if err != nil {
		panic(err)
	}
	return string(data)
}

// Ensure the signatures of exposed APIs don't accidentally change.
var (
	_ func([]byte) *MIME             = Detect
	_ func(io.Reader) (*MIME, error) = DetectReader
	_ func(string) (*MIME, error)    = DetectFile
	_ func(string, ...string) bool   = EqualsAny
	_ func(uint32)                   = SetLimit
	_ func(string) *MIME             = Lookup
	m                                = &MIME{}
	_ func() string                  = m.String
	_ func() string                  = m.Extension
	_ func() *MIME                   = m.Parent
	_ func(string) bool              = m.Is

	_ func(func([]byte, uint32) bool, string, string, ...string) = Extend
	_ func(func([]byte, uint32) bool, string, string, ...string) = m.Extend
)
