# Ring API Go Implementation - Notes

## Implementation Summary

This document provides technical notes about the Go implementation of the Ring API client.

## Completed Features

### ✅ Phase 1: Core Infrastructure
- **types.go** - Complete type definitions for all Ring device types and API responses
- **errors.go** - Custom error types with Ring-specific error codes
- **rest_client.go** - Full HTTP client with:
  - Automatic token refresh
  - Request retry logic
  - Context support
  - Configurable timeouts
  - Custom headers and authentication
- **auth.go** - Authentication helpers:
  - Hardware ID generation
  - Refresh token parsing/encoding
  - Token file management
  - Battery level calculation

### ✅ Phase 2: Main API Client
- **client.go** - RingAPI main client:
  - Location management
  - Device discovery and initialization
  - Automatic device type detection
  - Caching of locations/devices
- **location.go** - Location management:
  - Multi-device support per location
  - Address formatting
  - Hub detection
  - Clean disconnect handling

### ✅ Phase 3: Ring Intercom (Priority)
- **intercom.go** - Full Ring Intercom implementation:
  - Unlock door command
  - Battery level monitoring
  - Ding event notifications
  - Unlock event notifications
  - Push notification processing
  - Auto-subscribe to events
  - Thread-safe data access

### ✅ Phase 4: Additional Devices
- **camera.go** - Camera/Doorbell support:
  - Light control
  - Siren control
  - Ding notifications
  - Motion notifications
  - Battery monitoring
- **chime.go** - Chime support:
  - Volume control (0-11)
  - Test sound playback
  - Audio snooze functionality
- **alarm.go** - Alarm system support:
  - Arm/disarm modes (none/some/all)
  - Mode getting/setting
  - Battery monitoring
- **lock.go** - Smart lock support:
  - Lock/unlock commands
  - State retrieval
  - Third-party device support

### ✅ Phase 5: CLI Tool
- **cmd/ringcli/main.go** - Full-featured CLI:
  - Authentication management
  - Location listing
  - Device listing with status
  - Intercom unlock/status
  - Camera light/siren control
  - Alarm mode setting
  - Chime volume/test
  - User profile retrieval
  - Flexible token management (file, env var, flag)

### ✅ Phase 6: Testing
- **auth_test.go** - Authentication tests
- **rest_client_test.go** - REST client tests
- **intercom_test.go** - Intercom device tests
- **internal/mock/responses.go** - Mock API responses
- All tests use table-driven approach
- Coverage of main functionality paths

### ✅ Phase 7: Camera Streaming Research
Documented in README.md under "Future Work" section:
- Ring uses SIP protocol for video
- Requires custom SIP client
- Media is H.264/AAC encrypted
- High implementation complexity
- Deferred to future releases

## Architecture Decisions

### 1. Package Structure
```
ringapi/
├── pkg/ring/          # Main library package
├── cmd/ringcli/       # CLI application
└── internal/mock/     # Internal mocking utilities
```

**Rationale**: Clean separation of library (pkg) vs application (cmd), with internal-only testing utilities.

### 2. Device Interfaces
All devices implement a base `Device` interface, with `BaseDevice` providing common functionality. Each device type embeds `BaseDevice` and adds specific methods.

**Rationale**: Code reuse through composition, type-safe device handling, and extensibility.

### 3. Concurrency Model
- Uses `sync.RWMutex` for data access protection
- Channels for event notifications (ding, unlock, motion)
- Context-based cancellation support
- Buffered channels to prevent blocking

**Rationale**: Thread-safe operations, non-blocking events, proper cleanup.

### 4. Authentication Flow
```
RefreshToken -> AuthConfig -> Access Token -> API Requests
     ^                                            |
     |_____________ Token Refresh _______________|
```

Tokens are automatically refreshed 60 seconds before expiration.

**Rationale**: Automatic token management reduces user burden and prevents auth failures.

### 5. Error Handling
- Custom `RingError` type with status codes
- Wrapped errors with context (`fmt.Errorf` with `%w`)
- Known error code mapping

**Rationale**: Informative errors, proper error propagation, Ring-specific error handling.

## API Endpoints Used

Based on reverse-engineering of the TypeScript implementation:

### Authentication
- `POST https://oauth.ring.com/oauth/token` - Token refresh

### Session Management
- `POST https://api.ring.com/clients_api/session` - Create session

### Device Discovery
- `GET https://api.ring.com/clients_api/ring_devices` - Get all devices
- `GET https://api.ring.com/devices/v1/locations` - Get locations

### Intercom Commands
- `PUT https://api.ring.com/commands/v1/devices/{id}/device_rpc` - Unlock door
  - JSON-RPC 2.0 format
  - Method: `unlock_door`
  - Params: `door_id: 0, user_id: 0`

### Camera Commands
- `PUT https://api.ring.com/commands/v1/devices/{id}/light_toggle` - Light control
- `PUT https://api.ring.com/commands/v1/devices/{id}/siren_toggle` - Siren control

### Chime Commands
- `PUT https://api.ring.com/clients_api/chimes/{id}` - Set volume
- `POST https://api.ring.com/clients_api/chimes/{id}/play_sound` - Test sound
- `PUT https://api.ring.com/clients_api/chimes/{id}/do_not_disturb` - Snooze

### Alarm Commands
- `GET https://api.ring.com/clients_api/locations/{id}/mode` - Get alarm mode
- `PUT https://api.ring.com/clients_api/locations/{id}/mode` - Set alarm mode

### Event Subscription
- `POST https://api.ring.com/clients_api/doorbots/{id}/subscribe` - Subscribe to events
- `POST https://api.ring.com/clients_api/doorbots/{id}/unsubscribe` - Unsubscribe

## Key Differences from TypeScript Implementation

### 1. No RxJS
- Go doesn't have RxJS
- Used channels instead of observables
- Event streams via `<-chan struct{}`

### 2. Explicit Context
- All API calls require `context.Context`
- Enables timeout/cancellation at call site
- Better suited to Go idioms

### 3. No Push Notifications Server
- TypeScript version includes full push notification server
- Go version provides methods to process notifications
- User can implement their own push server if needed

### 4. Simpler Device Updates
- No automatic polling implemented in library
- User can implement polling if desired
- Focuses on explicit control

### 5. Synchronous API
- No promises/async-await
- Uses standard Go error return
- Simpler error handling

## Testing Strategy

### Unit Tests
- Mock HTTP responses in-memory
- Test edge cases (empty values, wrong types)
- Table-driven tests for multiple scenarios
- No real API calls needed

### Integration Tests
- Would require real Ring account (not included)
- CLI can be used for manual integration testing
- See README for CLI usage examples

## Known Limitations

### 1. No Camera Streaming
- Requires SIP protocol implementation
- High complexity
- Deferred to future work

### 2. No Push Notification Server
- Library can process notifications
- User must implement their own push server
- TypeScript version includes this (based on Firebase)

### 3. Limited Alarm Device Support
- Only base station implemented
- Sensors, keypads not yet supported
- Can be added following same pattern

### 4. No Video History API
- Ring stores video recordings
- API endpoints exist but not implemented
- Can be added in future

### 5. No OAuth 2FA Flow
- Only refresh token auth supported
- Users must obtain token via TypeScript CLI
- Full OAuth flow deferred

## Performance Considerations

### 1. API Rate Limiting
- Ring enforces rate limits
- No automatic rate limiting in library
- User should implement backoff if needed

### 2. Battery Drain
- Frequent API calls can drain device batteries
- Minimize polling frequency
- Use push notifications instead when possible

### 3. Memory Usage
- Devices cached after first fetch
- Location data cached
- Call `RefreshDevices()` to update

### 4. Goroutine Leaks
- Always call `Disconnect()` when done
- Closes all channels
- Prevents goroutine leaks

## Security Considerations

### 1. Token Storage
- Default location: `~/.ringapi/token`
- File permissions: 0600 (owner read/write only)
- Never log or print tokens

### 2. HTTPS Only
- All Ring API calls use HTTPS
- Custom HTTP client support for proxies
- Certificate validation enabled

### 3. No Token Expiration
- Refresh tokens don't expire
- Ring may invalidate remotely
- User should handle token refresh failures

## Future Enhancements

### High Priority
1. **Push Notification Server** - Full Firebase Cloud Messaging integration
2. **Camera Streaming** - SIP client for live video
3. **Video History API** - Access recorded videos

### Medium Priority
4. **Alarm Sensors/Keypads** - Full alarm system support
5. **Lights/Switches** - Smart lighting control
6. **OAuth 2FA Flow** - Full authentication in Go

### Low Priority
7. **WebSockets** - Real-time event streaming
8. **Rate Limiting** - Automatic backoff
9. **Caching** - Redis/file-based caching

## Contributing Guidelines

### Code Style
- Follow standard Go conventions
- Run `gofmt` before committing
- Use meaningful variable names
- Add comments for exported functions

### Testing
- Add tests for new features
- Maintain >80% test coverage
- Use table-driven tests
- Mock external dependencies

### Documentation
- Update README for user-facing changes
- Add godoc comments
- Include usage examples
- Update IMPLEMENTATION_NOTES for architecture changes

## Maintenance

### Dependencies
- Minimal external dependencies
- Only cobra/viper for CLI
- Standard library for everything else
- Run `go mod tidy` regularly

### Breaking Changes
- Follow semantic versioning
- Document breaking changes
- Provide migration guide
- Deprecated features before removal

### Ring API Changes
- Monitor Ring app updates
- Test after Ring releases
- Update API endpoints as needed
- Document changes in CHANGELOG

## Conclusion

This implementation provides a solid foundation for Go developers to interact with Ring devices. The focus on Ring Intercom support addresses the user's priority, while providing comprehensive support for other device types.

The architecture is extensible, making it easy to add new device types or features as the Ring API evolves or new devices are released.

The CLI tool provides immediate value for automation scripts and manual device control, while the library enables integration into larger Go applications.

