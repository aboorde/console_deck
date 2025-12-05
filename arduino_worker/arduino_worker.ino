// Arduino Uno -- Console Deck worker

#define CLK 5
#define DT 4
#define SW 3

// const int buttonPins[] = {A1, A2, A0, 11, 10, 9, 2, 6, 7, 2};  // ultimi = MEDIA
const int buttonPins[] = {6, 7, 8, 9, 10, 11, 12, A0, A1, 2};

// Debounce timing
#define DEBOUNCE_MS 50
#define ENCODER_SW_DEBOUNCE_MS 150

// Button state tracking
unsigned long lastButtonTime[10] = {0};
bool lastButtonState[10] = {HIGH, HIGH, HIGH, HIGH, HIGH, HIGH, HIGH, HIGH, HIGH, HIGH};

// Encoder switch state tracking
unsigned long lastEncoderSwTime = 0;
bool lastEncoderSwState = HIGH;

// Encoder rotation state
int counter = 0;
int currentStateCLK;
int lastStateCLK;

void setup() {
  Serial.begin(9600);

  // Encoder
  pinMode(CLK, INPUT);
  pinMode(DT, INPUT);
  pinMode(SW, INPUT_PULLUP);
  lastStateCLK = digitalRead(CLK);

  // Pulsanti
  for (int i = 0; i < 10; i++) {
    pinMode(buttonPins[i], INPUT_PULLUP);
  }
}

void loop() {
  unsigned long now = millis();

  // Encoder rotation
  currentStateCLK = digitalRead(CLK);
  if (currentStateCLK != lastStateCLK) {
    if (digitalRead(DT) != currentStateCLK) {
      counter++;
    } else {
      counter--;
    }
    Serial.print("VOLUME_");
    Serial.println(counter);
  }
  lastStateCLK = currentStateCLK;

  // Encoder switch - non-blocking debounce
  bool swReading = digitalRead(SW);
  if (swReading == LOW && lastEncoderSwState == HIGH) {
    if (now - lastEncoderSwTime > ENCODER_SW_DEBOUNCE_MS) {
      Serial.println("MUTE");
      lastEncoderSwTime = now;
    }
  }
  lastEncoderSwState = swReading;

  // Buttons - non-blocking debounce, single press only
  for (int i = 0; i < 10; i++) {
    bool reading = digitalRead(buttonPins[i]);

    // Detect HIGH->LOW transition (button press)
    if (reading == LOW && lastButtonState[i] == HIGH) {
      if (now - lastButtonTime[i] > DEBOUNCE_MS) {
        if (i < 9) {
          Serial.print("BUTTON_");
          Serial.println(i + 1);
        } else {
          Serial.println("MEDIA");
        }
        lastButtonTime[i] = now;
      }
    }
    lastButtonState[i] = reading;
  }
}