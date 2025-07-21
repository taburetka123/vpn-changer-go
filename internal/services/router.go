package services

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

// RouterService handles communication with the router
type RouterService struct {
	config *ConfigService
	logger *LoggingService
}

// NewRouterService creates a new router service
func NewRouterService(config *ConfigService, logger *LoggingService) *RouterService {
	return &RouterService{
		config: config,
		logger: logger,
	}
}

// SwitchPolicy switches the router policy via telnet
func (rs *RouterService) SwitchPolicy(policyName string) error {
	rs.logger.Info(fmt.Sprintf("[VPN] Starting policy switch to '%s'", policyName))

	config := rs.config.GetConfig()
	router := config.Router

	rs.logger.Info(fmt.Sprintf("[VPN] Connecting to %s:%d...", router.HostIP, router.TelnetPort))

	// Connect to router via telnet
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", router.HostIP, router.TelnetPort), 10*time.Second)
	if err != nil {
		rs.logger.Error("[VPN] Failed to connect to router", err)
		return fmt.Errorf("failed to connect to router: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			rs.logger.Error("[VPN] Failed to close connection", err)
		}
	}()

	rs.logger.Info("[VPN] Connected to router")

	// Set connection timeout
	if err := conn.SetDeadline(time.Now().Add(30 * time.Second)); err != nil {
		rs.logger.Error("[VPN] Failed to set connection deadline", err)
		return fmt.Errorf("failed to set connection deadline: %w", err)
	}

	writer := bufio.NewWriter(conn)

	// Wait for initial prompt
	rs.logger.Info("[VPN] Waiting for initial prompt...")
	time.Sleep(2 * time.Second)

	// Send username
	rs.logger.Info(fmt.Sprintf("[VPN] Sending username: %s", router.Username))
	if _, err := writer.WriteString(router.Username + "\n"); err != nil {
		return fmt.Errorf("failed to send username: %w", err)
	}
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("failed to flush writer: %w", err)
	}
	time.Sleep(1 * time.Second)

	// Send password
	rs.logger.Info("[VPN] Sending password")
	if _, err := writer.WriteString(router.Password + "\n"); err != nil {
		return fmt.Errorf("failed to send password: %w", err)
	}
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("failed to flush writer: %w", err)
	}
	time.Sleep(1 * time.Second)

	// Execute policy change command
	command := fmt.Sprintf("ip hotspot host %s policy %s", router.MacAddress, policyName)
	rs.logger.Info(fmt.Sprintf("[VPN] Sending command: %s", command))
	if _, err := writer.WriteString(command + "\n"); err != nil {
		return fmt.Errorf("failed to send policy command: %w", err)
	}
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("failed to flush writer: %w", err)
	}
	time.Sleep(1 * time.Second)

	// Save configuration
	rs.logger.Info("[VPN] Sending 'system configuration save'")
	if _, err := writer.WriteString("system configuration save\n"); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("failed to flush writer: %w", err)
	}
	time.Sleep(1 * time.Second)

	// Exit
	rs.logger.Info("[VPN] Sending 'exit'")
	if _, err := writer.WriteString("exit\n"); err != nil {
		return fmt.Errorf("failed to exit: %w", err)
	}
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("failed to flush writer: %w", err)
	}
	time.Sleep(500 * time.Millisecond)

	// Update current policy in config
	if err := rs.config.UpdateCurrentPolicy(policyName); err != nil {
		rs.logger.Error("[VPN] Failed to update current policy", err)
		return fmt.Errorf("failed to update current policy: %w", err)
	}

	rs.logger.Info(fmt.Sprintf("[VPN] Policy switch to '%s' completed successfully", policyName))
	return nil
}

// TestConnection tests the connection to the router
func (rs *RouterService) TestConnection() error {
	config := rs.config.GetConfig()
	router := config.Router

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", router.HostIP, router.TelnetPort), 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to router: %w", err)
	}
	if err := conn.Close(); err != nil {
		rs.logger.Error("[VPN] Failed to close test connection", err)
	}

	return nil
}

// GetCurrentPolicy queries the router for the current policy
func (rs *RouterService) GetCurrentPolicy() (string, error) {
	config := rs.config.GetConfig()
	router := config.Router

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", router.HostIP, router.TelnetPort), 10*time.Second)
	if err != nil {
		// If we can't query, return the stored current policy
		return config.CurrentPolicy, nil
	}
	defer func() {
		if err := conn.Close(); err != nil {
			rs.logger.Error("[VPN] Failed to close connection", err)
		}
	}()

	if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		rs.logger.Error("[VPN] Failed to set connection deadline", err)
		return config.CurrentPolicy, nil
	}

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	// Wait for initial prompt
	time.Sleep(2 * time.Second)

	// Send username
	if _, err := writer.WriteString(router.Username + "\n"); err != nil {
		return config.CurrentPolicy, nil
	}
	if err := writer.Flush(); err != nil {
		return config.CurrentPolicy, fmt.Errorf("failed to flush writer: %w", err)
	}
	time.Sleep(1 * time.Second)

	// Send password
	if _, err := writer.WriteString(router.Password + "\n"); err != nil {
		return config.CurrentPolicy, nil
	}
	if err := writer.Flush(); err != nil {
		return config.CurrentPolicy, fmt.Errorf("failed to flush writer: %w", err)
	}
	time.Sleep(1 * time.Second)

	// Query current host policy
	command := fmt.Sprintf("ip hotspot host %s", router.MacAddress)
	if _, err := writer.WriteString(command + "\n"); err != nil {
		return config.CurrentPolicy, nil
	}
	if err := writer.Flush(); err != nil {
		return config.CurrentPolicy, fmt.Errorf("failed to flush writer: %w", err)
	}
	time.Sleep(1 * time.Second)

	// Read response
	var response strings.Builder
	for i := 0; i < 10; i++ {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		response.WriteString(line)
		if strings.Contains(line, "policy") {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Exit
	if _, err := writer.WriteString("exit\n"); err != nil {
		rs.logger.Error("[VPN] Failed to send exit command", err)
	}
	if err := writer.Flush(); err != nil {
		rs.logger.Error("[VPN] Failed to flush writer", err)
	}

	// Parse response to extract policy name
	responseStr := response.String()
	if policyIndex := strings.Index(responseStr, "policy"); policyIndex >= 0 {
		policyLine := responseStr[policyIndex:]
		parts := strings.Fields(policyLine)
		if len(parts) > 1 {
			return strings.TrimSpace(parts[1]), nil
		}
	}

	return config.CurrentPolicy, nil
}
