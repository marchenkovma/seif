# Настоящие нажатия для Chromium под Xvfb: горячие клавиши браузера и его
# собственные окна через DevTools недоступны. keys.py ctrl+shift+l | enter | click X Y
import ctypes, sys, time
x = ctypes.CDLL('libX11.so.6'); xt = ctypes.CDLL('libXtst.so.6')
x.XOpenDisplay.restype = ctypes.c_void_p; x.XStringToKeysym.restype = ctypes.c_ulong
d = ctypes.c_void_p(x.XOpenDisplay(None))
names = {'ctrl': 'Control_L', 'shift': 'Shift_L', 'enter': 'Return', 'tab': 'Tab', 'space': 'space', 'esc': 'Escape'}
def code(k): return x.XKeysymToKeycode(d, ctypes.c_ulong(x.XStringToKeysym(names.get(k, k).encode())))
if sys.argv[1] == 'click':
    xt.XTestFakeMotionEvent(d, -1, int(sys.argv[2]), int(sys.argv[3]), 0); x.XFlush(d); time.sleep(.2)
    for down in (1, 0): xt.XTestFakeButtonEvent(d, 1, down, 0); x.XFlush(d); time.sleep(.05)
else:
    for combo in sys.argv[1:]:
        keys = [code(k) for k in combo.split('+')]
        for k in keys: xt.XTestFakeKeyEvent(d, k, 1, 0)
        for k in reversed(keys): xt.XTestFakeKeyEvent(d, k, 0, 0)
        x.XFlush(d); time.sleep(.3)
x.XCloseDisplay(d)
