## [1.0.1](https://github.com/daryltucker/hue-tui/compare/v1.0.0...v1.0.1) (2026-12-05)

### Bug Fixes

* **api:** surface bridge 207 multi-status as readable partial errors ([0e94863](https://github.com/daryltucker/hue-tui/commit/0e9486333293926510129459045d4c97b4122f3d))

# 1.0.0 (2026-12-05)

### Bug Fixes

* add missing cmd/hue/main.go entrypoint ([961a787](https://github.com/daryltucker/hue-tui/commit/961a787a6b5c4c5ffab196da5b4002d3d623bec6))
* **ci:** reorder semantic-release plugins to fix goreleaser build ([20cb77e](https://github.com/daryltucker/hue-tui/commit/20cb77ef4683cb590975545c0a178af4da793b0a))
* **demo:** correct navigation to show color changes in tape ([7eded60](https://github.com/daryltucker/hue-tui/commit/7eded607433b4539c1ac8daf73d4b8fb3261c7e1))
* handle all unchecked errors for golangci-lint v2 ([569d858](https://github.com/daryltucker/hue-tui/commit/569d858fd730401d72c158c1de7721605e309211))
* **lint:** handle Body.Close() error returns ([54f6f98](https://github.com/daryltucker/hue-tui/commit/54f6f986d2d1673a6437d71e48b273f4a717fac8))
* **lint:** use copy() instead of loop and format code ([edcf957](https://github.com/daryltucker/hue-tui/commit/edcf957a53606dd16668eb95a97c96b1d5589095))
* resolve golangci-lint errors ([bf2ee4b](https://github.com/daryltucker/hue-tui/commit/bf2ee4ba0b55a95378f1770160c3da38de30af91))
* **screens:** write formatted strings via fmt.Fprintf ([cfa00b3](https://github.com/daryltucker/hue-tui/commit/cfa00b3559bcd4bcd309d7fade947449c1b21222))

### Features

* **automations:** edit, add and delete ([d93b63b](https://github.com/daryltucker/hue-tui/commit/d93b63b8270034b3d47ab65710c54fd5e39f6020))
* **automations:** viewer, room badges, toggle and panel fixes ([d8cc8f2](https://github.com/daryltucker/hue-tui/commit/d8cc8f2455d53dad349964d5fcaf2ff61e71dc62))
* **controls:** read-only tap-switch viewer ([dae5aff](https://github.com/daryltucker/hue-tui/commit/dae5aff5c3cd41354ef9fc60488a0bf490148390))
* **demo:** add full demo mode for VHS recordings ([bb30c94](https://github.com/daryltucker/hue-tui/commit/bb30c94759254604de166b0b2af4d898e718ce68))
* **events:** add real-time light state updates via SSE ([261423a](https://github.com/daryltucker/hue-tui/commit/261423abec953e6bf6ada028375d9a728d1c6a5c))
* init ([8cc7306](https://github.com/daryltucker/hue-tui/commit/8cc7306aad98f0670f0b0296f12ed098305e0537))
* **modals:** shared chrome, narrow-safe help ([c093e70](https://github.com/daryltucker/hue-tui/commit/c093e7082355a6695196f86e31ebed60cb95bf55))
* **mouse:** click-to-select and wheel-scroll ([2d4fee0](https://github.com/daryltucker/hue-tui/commit/2d4fee0ea946d20d82b6b0ddb41e9146e4496641))
* **pending:** extend pending tracking to hue/saturation color changes ([ef06222](https://github.com/daryltucker/hue-tui/commit/ef0622260764f2eade80abddc3b6b3eb902ca031))
* **scenes:** dynamic badge and animated recall ([e299044](https://github.com/daryltucker/hue-tui/commit/e2990441909462e1cb2892beec976673740dc581))
* **scenes:** filter scenes modal to current room ([a4a7f5b](https://github.com/daryltucker/hue-tui/commit/a4a7f5ba1c7afa500c201d10d25e9d120692f793))
* **ui:** sort rooms and lights alphabetically ([a8be66e](https://github.com/daryltucker/hue-tui/commit/a8be66eed1780f1f9f1abc20df979ae784495020))
* **zones:** first-class zone rows ([faaae4a](https://github.com/daryltucker/hue-tui/commit/faaae4ac06d985a72b13eed650c7ba99148be12b))

## [1.4.1](https://github.com/angristan/hue-tui/compare/v1.4.0...v1.4.1) (2025-12-27)


### Bug Fixes

* **demo:** correct navigation to show color changes in tape ([7eded60](https://github.com/angristan/hue-tui/commit/7eded607433b4539c1ac8daf73d4b8fb3261c7e1))

# [1.4.0](https://github.com/angristan/hue-tui/compare/v1.3.0...v1.4.0) (2025-12-27)


### Bug Fixes

* **lint:** use copy() instead of loop and format code ([edcf957](https://github.com/angristan/hue-tui/commit/edcf957a53606dd16668eb95a97c96b1d5589095))


### Features

* **demo:** add full demo mode for VHS recordings ([bb30c94](https://github.com/angristan/hue-tui/commit/bb30c94759254604de166b0b2af4d898e718ce68))

# [1.3.0](https://github.com/angristan/hue-tui/compare/v1.2.0...v1.3.0) (2025-12-26)


### Features

* **pending:** extend pending tracking to hue/saturation color changes ([ef06222](https://github.com/angristan/hue-tui/commit/ef0622260764f2eade80abddc3b6b3eb902ca031))

# [1.2.0](https://github.com/angristan/hue-tui/compare/v1.1.0...v1.2.0) (2025-12-26)


### Bug Fixes

* **lint:** handle Body.Close() error returns ([54f6f98](https://github.com/angristan/hue-tui/commit/54f6f986d2d1673a6437d71e48b273f4a717fac8))


### Features

* **events:** add real-time light state updates via SSE ([261423a](https://github.com/angristan/hue-tui/commit/261423abec953e6bf6ada028375d9a728d1c6a5c))
* **ui:** sort rooms and lights alphabetically ([a8be66e](https://github.com/angristan/hue-tui/commit/a8be66eed1780f1f9f1abc20df979ae784495020))

# [1.1.0](https://github.com/angristan/hue-tui/compare/v1.0.2...v1.1.0) (2025-12-26)


### Features

* **scenes:** filter scenes modal to current room ([a4a7f5b](https://github.com/angristan/hue-tui/commit/a4a7f5ba1c7afa500c201d10d25e9d120692f793))

## [1.0.2](https://github.com/angristan/hue-tui/compare/v1.0.1...v1.0.2) (2025-12-26)


### Bug Fixes

* add missing cmd/hue/main.go entrypoint ([961a787](https://github.com/angristan/hue-tui/commit/961a787a6b5c4c5ffab196da5b4002d3d623bec6))

## [1.0.1](https://github.com/angristan/hue-tui/compare/v1.0.0...v1.0.1) (2025-12-26)


### Bug Fixes

* **ci:** reorder semantic-release plugins to fix goreleaser build ([20cb77e](https://github.com/angristan/hue-tui/commit/20cb77ef4683cb590975545c0a178af4da793b0a))

# 1.0.0 (2025-12-26)


### Bug Fixes

* handle all unchecked errors for golangci-lint v2 ([569d858](https://github.com/angristan/hue-tui/commit/569d858fd730401d72c158c1de7721605e309211))
* resolve golangci-lint errors ([bf2ee4b](https://github.com/angristan/hue-tui/commit/bf2ee4ba0b55a95378f1770160c3da38de30af91))


### Features

* init ([8cc7306](https://github.com/angristan/hue-tui/commit/8cc7306aad98f0670f0b0296f12ed098305e0537))
