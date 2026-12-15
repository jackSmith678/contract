//go:build cgo

package main

/*
#cgo LDFLAGS: -framework CoreGraphics -framework ImageIO -framework CoreFoundation
#include <CoreGraphics/CoreGraphics.h>
#include <ImageIO/ImageIO.h>
#include <stdlib.h>
#include <string.h>
static CFURLRef fileURL(const char* path) {
 return CFURLCreateFromFileSystemRepresentation(NULL,(const UInt8*)path,strlen(path),false);
}
static int jpegPage(const char *path,int n,const char *target){
 CFURLRef url=fileURL(path);
 CGPDFDocumentRef doc=CGPDFDocumentCreateWithURL(url);
 CFRelease(url);
 if(!doc)return 0;
 CGPDFPageRef page=CGPDFDocumentGetPage(doc,n);
 if(!page){CGPDFDocumentRelease(doc);return 0;}
 CGRect box=CGPDFPageGetBoxRect(page,kCGPDFMediaBox);
 size_t w=box.size.width*2.5,h=box.size.height*2.5;
 CGColorSpaceRef color=CGColorSpaceCreateDeviceRGB();
 CGContextRef ctx=CGBitmapContextCreate(NULL,w,h,8,0,color,(CGBitmapInfo)kCGImageAlphaNoneSkipLast);
 CGColorSpaceRelease(color);
 if(!ctx){CGPDFDocumentRelease(doc);return 0;}
 CGRect canvas=CGRectMake(0,0,w,h);
 CGContextSetRGBFillColor(ctx,1,1,1,1);
 CGContextFillRect(ctx,canvas);
 CGContextConcatCTM(ctx,CGPDFPageGetDrawingTransform(page,kCGPDFMediaBox,canvas,0,true));
 CGContextDrawPDFPage(ctx,page);
 CGImageRef img=CGBitmapContextCreateImage(ctx);
 CGContextRelease(ctx);CGPDFDocumentRelease(doc);
 if(!img)return 0;
 url=fileURL(target);
 CGImageDestinationRef dst=CGImageDestinationCreateWithURL(url,CFSTR("public.jpeg"),1,NULL);
 CFRelease(url);
 if(!dst){CGImageRelease(img);return 0;}
 CGImageDestinationAddImage(dst,img,NULL);
 int ok=CGImageDestinationFinalize(dst);
 CFRelease(dst);CGImageRelease(img);return ok;
}
*/
import "C"
import (
	"context"
	"errors"
	"strconv"
	"unsafe"
)

func renderPage(ctx context.Context, path, page, prefix string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	p, t := C.CString(path), C.CString(prefix+".jpg")
	defer C.free(unsafe.Pointer(p))
	defer C.free(unsafe.Pointer(t))
	n, _ := strconv.Atoi(page)
	if C.jpegPage(p, C.int(n), t) == 0 {
		return errors.New("PDF 页面渲染失败")
	}
	return nil
}
