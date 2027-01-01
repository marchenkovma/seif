"""Накладывает подписи на ролик из Recordly и сжимает его: captions.py папка выход.mp4

Подписи не в проекте Recordly: там они привязаны к окну и при наезде уходят из кадра.
"""
import json
import subprocess
import sys

folder, out = sys.argv[1:]
filters = ['scale=1920:-2']
for i, note in enumerate(json.load(open(folder + '/notes.json'))):
    open(f'/tmp/note{i}', 'w').write(note['text'])
    a, b = note['startMs'] / 1000 + .15, note['endMs'] / 1000
    fade = f'min(1,min((t-{a})/0.25,({b}-t)/0.25))'
    filters.append(f"drawtext=fontfile=/fonts/seguisb.ttf:textfile=/tmp/note{i}:fontsize=40:fontcolor=white:box=1:boxcolor=0x111614@0.88:boxborderw=22:"
                   f"x=(w-tw)/2:y=h-112:alpha='{fade}':enable='between(t,{a},{b})'")
subprocess.run(['ffmpeg', '-v', 'error', '-y', '-i', folder + '/demo.mp4', '-vf', ','.join(filters), '-an',
                '-c:v', 'libx264', '-preset', 'slow', '-crf', '23', '-pix_fmt', 'yuv420p', '-movflags', '+faststart', out], check=True)
# Для README: GitHub не показывает видео из репозитория, а анимированная картинка играет сама.
subprocess.run(['ffmpeg', '-v', 'error', '-y', '-i', out, '-vf', 'fps=12,scale=1280:-2:flags=lanczos',
                '-c:v', 'libwebp_anim', '-quality', '72', '-compression_level', '4', '-loop', '0', out.rsplit('.', 1)[0] + '.webp'], check=True)
