import cv2
import requests
import time
import base64
import numpy as np

SERVER_URL = "http://10.19.45.208:8080/event"  # ubah IP ke server lo kalau beda laptop

cap = cv2.VideoCapture(0)
time.sleep(2)

ret, frame1 = cap.read()
ret, frame2 = cap.read()

print("🎥 Camera started. Monitoring for motion...")

while True:
    diff = cv2.absdiff(frame1, frame2)
    gray = cv2.cvtColor(diff, cv2.COLOR_BGR2GRAY)
    blur = cv2.GaussianBlur(gray, (5, 5), 0)
    _, thresh = cv2.threshold(blur, 25, 255, cv2.THRESH_BINARY)
    dilated = cv2.dilate(thresh, None, iterations=3)
    contours, _ = cv2.findContours(dilated, cv2.RETR_TREE, cv2.CHAIN_APPROX_SIMPLE)

    motion_detected = any(cv2.contourArea(c) > 10000 for c in contours)

    if motion_detected:
        print("🚨 Motion detected! Sending event...")

        # encode frame jadi base64
        _, buffer = cv2.imencode('.jpg', frame2)
        jpg_as_text = base64.b64encode(buffer).decode('utf-8')

        try:
            payload = {
                "event": "trash_detected",
                "location": "Laptop Camera",
                "image": jpg_as_text
            }
            res = requests.post(SERVER_URL, json=payload, timeout=5)
            print(f"✅ Sent! Server response: {res.status_code}")
        except Exception as e:
            print("❌ Error sending event:", e)

        time.sleep(5)

    frame1 = frame2
    ret, frame2 = cap.read()
    if not ret:
        break

    cv2.imshow("Camera Feed", frame2)
    if cv2.waitKey(10) == 27:  # ESC untuk keluar
        break

cap.release()
cv2.destroyAllWindows()
