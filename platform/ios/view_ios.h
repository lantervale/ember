#include <stdint.h>

// ember_run hands the main thread to UIKit, which never gives it back.
void ember_run(void);

// ember_clipboard is the clipboard's text, to free, or NULL when it holds none.
char *ember_clipboard(void);
void ember_set_clipboard(const char *text);

// ember_keyboard shows the screen's keyboard, or puts it away.
void ember_keyboard(int shown);
