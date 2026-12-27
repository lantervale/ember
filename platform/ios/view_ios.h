#include <stdint.h>

// ember_run hands the main thread to UIKit, which never gives it back.
void ember_run(void);

// ember_rest stops the screen's refreshes for seconds, or until ember_awake when it is less
// than nothing. ember_wake has emberWoken called on the main thread, from any other.
void ember_rest(double seconds);
void ember_awake(void);
void ember_wake(void);

// ember_clipboard is the clipboard's text, to free, or NULL when it holds none.
char *ember_clipboard(void);
void ember_set_clipboard(const char *text);

// ember_keyboard shows the screen's keyboard, or puts it away.
void ember_keyboard(int shown);
