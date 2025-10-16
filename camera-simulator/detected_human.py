import cv2
import requests
import time
from datetime import datetime

SERVER_UPLOAD = "http://10.19.45.208:8080/upload"

hog = cv2.HOGDescriptor()
hog.setSVMDetector(cv2.HOGDescriptor_getDefaultPeopleDetector())

cap = cv2.VideoCapture(0)

if not cap.isOpened():
    print("❌ Kamera tidak bisa dibuka.")
    exit()

print("🎥 Kamera aktif. Deteksi manusia dimulai...")

last_send = 0

while True:
    ret, frame = cap.read()
    if not ret:
        break

    frame = cv2.resize(frame, (640, 480))
    boxes, weights = hog.detectMultiScale(frame, winStride=(8, 8))

    for (x, y, w, h) in boxes:
        cv2.rectangle(frame, (x, y), (x + w, y + h), (0, 255, 0), 2)

    if len(boxes) > 0:
        now = time.time()
        if now - last_send > 5:
            _, img_encoded = cv2.imencode(".jpg", frame)
            files = {"image": ("capture.jpg", img_encoded.tobytes(), "image/jpeg")}
            try:
                res = requests.post(SERVER_UPLOAD, files=files, timeout=3)
                print(f"✅ Gambar terkirim → {res.status_code}")
            except Exception as e:
                print(f"⚠️ Gagal upload: {e}")
            last_send = now

    cv2.imshow("Human Detection", frame)
    if cv2.waitKey(1) & 0xFF == ord('q'):
        break

cap.release()
cv2.destroyAllWindows()
