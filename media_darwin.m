//go:build darwin && cgo

#import <AppKit/AppKit.h>
#import <IOKit/hidsystem/ev_keymap.h>

// Media buttons use system-defined events rather than keyboard virtual codes.
CGEventRef createMediaEvent(int key, bool down) {
    @autoreleasepool {
        NSInteger state = (down ? NX_KEYDOWN : NX_KEYUP) << 8;
        NSEvent *event = [NSEvent otherEventWithType:NSEventTypeSystemDefined
            location:NSZeroPoint modifierFlags:state timestamp:0
            windowNumber:0 context:nil subtype:NX_SUBTYPE_AUX_CONTROL_BUTTONS
            data1:(key << 16) | state data2:-1];
        return event.CGEvent ? CGEventCreateCopy(event.CGEvent) : NULL;
    }
}

char *padReadText(int *oversize) {
    @autoreleasepool {
        NSString *text = [[NSPasteboard generalPasteboard] stringForType:NSPasteboardTypeString];
        if (!text) return NULL;
        if ([text lengthOfBytesUsingEncoding:NSUTF8StringEncoding] > 32768) {
            *oversize = 1;
            return NULL;
        }
        return strdup(text.UTF8String);
    }
}

int padWriteText(const char *utf8) {
    @autoreleasepool {
        NSString *text = [NSString stringWithUTF8String:utf8];
        if (!text) return 0;
        NSPasteboard *board = [NSPasteboard generalPasteboard];
        [board clearContents];
        return [board setString:text forType:NSPasteboardTypeString];
    }
}
