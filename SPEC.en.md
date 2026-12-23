[Русский](SPEC.md) | English

# Build an iOS 27 Screen Sharing Application

Create a screen-sharing solution for iPhones running **iOS 27**, with support for Windows computers.

The application must support two connection methods:

1. **USB cable — local screen sharing without internet.**
2. **Internet — remote screen sharing using a connection link.**

## Important

I want actual **screen sharing**, not a traditional screen mirroring application.

The purpose is to share my iPhone screen with another device or person in real time.

## 1. iOS 27 Compatibility

Research the screen-sharing capabilities introduced in iOS 27.

Pay special attention to Safari 27 and the `navigator.mediaDevices.getDisplayMedia()` API.

Determine whether screen sharing can work without installing an application on the iPhone.

Prioritize native iOS 27 functionality.

## 2. Screen Sharing Over the Internet

Implement browser-based screen sharing using WebRTC.

Expected workflow:

1. Open the website in Safari on iOS 27.
2. Click "Share Screen".
3. Grant screen-sharing permission.
4. Generate a sharing link.
5. Open that link on another device.
6. View the iPhone screen in real time.

The solution should work without installing an iPhone application whenever possible.

Verify that screen sharing continues when switching between iPhone applications.

## 3. USB Screen Sharing

Implement screen sharing through a USB connection between an iPhone and a Windows computer.

Requirements:

- No internet connection required.
- Low latency.
- Real-time screen transmission.
- Simple connection process.
- Automatic device detection where possible.

Investigate existing Windows-compatible USB screen capture methods.

Determine whether USB screen sharing can work without installing an iOS application.

If this is technically impossible, explain the limitation and implement the most practical alternative.

## 4. Windows Application

Create a lightweight Windows application that receives and displays the iPhone screen.

The interface should allow users to:

- Select USB or internet connection.
- Connect to an iPhone.
- View the shared screen.
- Adjust quality and frame rate.
- Start and stop sessions.

## 5. Performance

Optimize for:

- Minimal latency.
- 60 FPS where supported.
- High image quality.
- Low bandwidth consumption.
- Stable connections.

## 6. Implementation

Research existing open-source implementations before developing the project.

Use native iOS 27 browser capabilities wherever possible.

Do not require an iOS application unless technically necessary.

Use secure connections and require explicit screen-sharing permission.

Implement the solution and test the complete workflow.

## Final Goal

Create an iOS 27 screen-sharing solution that works over **USB and the internet**, preferably without installing anything on the iPhone.

The receiving device should be a Windows computer.

Prioritize actual functionality, low latency, and simplicity.
