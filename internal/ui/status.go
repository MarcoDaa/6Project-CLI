package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type Metric struct {
	Availability *float64
	Checks       int
	CoveragePct  *float64
}

type Service struct {
	Name         string
	Status       string
	Availability map[string]Metric
}

type Incident struct {
	Name, Status, StartedAt, UpdatedAt string
}

type Maintenance struct {
	Name, Status, ScheduledStart, ScheduledEnd string
}

type Personal struct {
	Status, Detail, Output, Type, Endpoint, Method, ASN string
}

type StatusData struct {
	Overall, UpdatedAt, POP, LookingGlass string
	Services                              []Service
	Incidents                             []Incident
	Maintenances                          []Maintenance
	Tunnel, BGP, VPN, RDNS                Personal
}

func (t *Theme) RenderStatus(data StatusData) {
	data.Services = append([]Service(nil), data.Services...)
	data.Incidents = append([]Incident(nil), data.Incidents...)
	data.Maintenances = append([]Maintenance(nil), data.Maintenances...)
	data.Overall = SanitizeText(data.Overall)
	data.UpdatedAt = SanitizeText(data.UpdatedAt)
	data.POP = SanitizeText(data.POP)
	data.LookingGlass = SanitizeText(data.LookingGlass)
	for i := range data.Services {
		data.Services[i].Name = SanitizeText(data.Services[i].Name)
		data.Services[i].Status = SanitizeText(data.Services[i].Status)
	}
	for i := range data.Incidents {
		data.Incidents[i].Name = SanitizeText(data.Incidents[i].Name)
		data.Incidents[i].Status = SanitizeText(data.Incidents[i].Status)
		data.Incidents[i].StartedAt = SanitizeText(data.Incidents[i].StartedAt)
		data.Incidents[i].UpdatedAt = SanitizeText(data.Incidents[i].UpdatedAt)
	}
	for i := range data.Maintenances {
		data.Maintenances[i].Name = SanitizeText(data.Maintenances[i].Name)
		data.Maintenances[i].Status = SanitizeText(data.Maintenances[i].Status)
		data.Maintenances[i].ScheduledStart = SanitizeText(data.Maintenances[i].ScheduledStart)
		data.Maintenances[i].ScheduledEnd = SanitizeText(data.Maintenances[i].ScheduledEnd)
	}
	for _, personal := range []*Personal{&data.Tunnel, &data.BGP, &data.VPN, &data.RDNS} {
		personal.Status = SanitizeText(personal.Status)
		personal.Detail = SanitizeText(personal.Detail)
		personal.Output = SanitizeText(personal.Output)
		personal.Type = SanitizeText(personal.Type)
		personal.Endpoint = SanitizeText(personal.Endpoint)
		personal.Method = SanitizeText(personal.Method)
		personal.ASN = SanitizeText(personal.ASN)
	}
	fmt.Fprintln(t.Out, t.Section("Network overview"))
	mark, overall := t.StatusMark(data.Overall)
	fmt.Fprintf(t.Out, "  %s  %s\n", mark, strings.ToUpper(overall))
	if data.POP != "" {
		t.KeyValue("Assigned POP", data.POP)
	}
	if data.UpdatedAt != "" {
		t.KeyValue("Updated", data.UpdatedAt)
	}

	fmt.Fprintln(t.Out, "\n"+t.Section("Network health"))
	metricsShown := false
	periods := []string{"7d", "30d", "90d"}
	for _, service := range data.Services {
		for _, period := range periods {
			metric, ok := service.Availability[period]
			if !ok || metric.Checks == 0 || metric.Availability == nil || (metric.CoveragePct != nil && *metric.CoveragePct < 95) {
				continue
			}
			metricsShown = true
			width := 20
			if t.Width < 45 {
				width = 8
			} else if t.Width < 60 {
				width = 12
			}
			if t.Width < 85 {
				fmt.Fprintf(t.Out, "  Availability %s %6.2f%% (%s)\n", t.Bar(*metric.Availability, width), *metric.Availability, period)
				if metric.CoveragePct != nil {
					fmt.Fprintf(t.Out, "    Coverage %.2f%%  ·  Checks %d\n", *metric.CoveragePct, metric.Checks)
				} else {
					fmt.Fprintf(t.Out, "    Checks %d\n", metric.Checks)
				}
			} else {
				fmt.Fprintf(t.Out, "  %-12s %s %6.2f%%", "Availability", t.Bar(*metric.Availability, width), *metric.Availability)
				if metric.CoveragePct != nil {
					fmt.Fprintf(t.Out, "  Coverage %6.2f%%", *metric.CoveragePct)
				}
				fmt.Fprintf(t.Out, "  Checks %d  Last %s\n", metric.Checks, period)
			}
		}
	}
	if !metricsShown {
		fmt.Fprintln(t.Out, "  Monitoring metrics unavailable")
	}

	fmt.Fprintln(t.Out, "\n"+t.Section("Services"))
	if len(data.Services) == 0 {
		fmt.Fprintln(t.Out, "  POP service data unavailable")
	}
	for _, service := range data.Services {
		serviceMark, serviceStatus := t.StatusMark(service.Status)
		if t.Width < 60 {
			t.WriteWrapped("  "+serviceMark+"  ", service.Name, t.Width-6)
			fmt.Fprintf(t.Out, "      %s\n", serviceStatus)
		} else if lipgloss.Width(service.Name)+lipgloss.Width(serviceStatus)+8 > t.Width {
			t.WriteWrapped("  "+serviceMark+"  ", service.Name, t.Width-6)
			fmt.Fprintf(t.Out, "      %s\n", serviceStatus)
		} else {
			fmt.Fprintf(t.Out, "  %s  %s  %s\n", serviceMark, service.Name, serviceStatus)
		}
	}

	fmt.Fprintln(t.Out, "\n"+t.Section("Incidents"))
	if len(data.Incidents) == 0 {
		t.WriteWrapped("  ", "No active or recorded incidents for your POP", t.Width-2)
	}
	for _, incident := range data.Incidents {
		incidentMark, incidentStatus := t.StatusMark(incident.Status)
		detail := incidentStatus
		if incident.StartedAt != "" {
			detail += " · since " + incident.StartedAt
		}
		if t.Width < 100 || lipgloss.Width(incident.Name)+lipgloss.Width(detail)+8 > t.Width {
			t.WriteWrapped("  "+incidentMark+"  ", incident.Name, t.Width-6)
			t.WriteWrapped("      ", detail, t.Width-6)
		} else {
			fmt.Fprintf(t.Out, "  %s  %s  %s\n", incidentMark, incident.Name, detail)
		}
	}

	fmt.Fprintln(t.Out, "\n"+t.Section("Maintenance"))
	if len(data.Maintenances) == 0 {
		t.WriteWrapped("  ", "No scheduled maintenance for your POP", t.Width-2)
	}
	for _, item := range data.Maintenances {
		maintenanceMark, maintenanceStatus := t.StatusMark("Maintenance")
		detail := maintenanceStatus
		if item.ScheduledStart != "" || item.ScheduledEnd != "" {
			detail += " · " + item.ScheduledStart + " to " + item.ScheduledEnd
		}
		if t.Width < 100 || lipgloss.Width(item.Name)+lipgloss.Width(detail)+8 > t.Width {
			t.WriteWrapped("  "+maintenanceMark+"  ", item.Name, t.Width-6)
			t.WriteWrapped("      ", detail, t.Width-6)
		} else {
			fmt.Fprintf(t.Out, "  %s  %s  %s\n", maintenanceMark, item.Name, detail)
		}
	}

	fmt.Fprintln(t.Out, "\n"+t.Section("Your connectivity"))
	t.renderPersonal("IPv6 tunnel", data.Tunnel, false)
	t.renderPersonal("BGP", data.BGP, true)
	t.renderPersonal("VPN", data.VPN, false)
	t.renderPersonal("rDNS", data.RDNS, false)
	if data.LookingGlass != "" {
		fmt.Fprintln(t.Out, "\n"+t.Section("Quick links"))
		t.WriteWrapped("  "+t.Glyph("↗", ">")+"  Looking Glass  ", data.LookingGlass, t.Width-2)
	}
}

func (t *Theme) renderPersonal(name string, personal Personal, showASN bool) {
	mark, status := t.StatusMark(personal.Status)
	if name == "VPN" && personal.Method != "" {
		name = personal.Method + " VPN"
	}
	label := t.Truncate(name, 16)
	if t.Width < 70 {
		fmt.Fprintf(t.Out, "  %s  %s\n", mark, label)
		t.WriteWrapped("    ", status, t.Width-4)
	} else {
		fmt.Fprintf(t.Out, "  %s  %-16s %s\n", mark, label, status)
	}
	if showASN && personal.ASN != "" {
		fmt.Fprintf(t.Out, "      Your ASN: %s\n", t.Style("primary", personal.ASN))
	}
	if personal.Type != "" {
		t.personalValue("Type", personal.Type)
	}
	if personal.Endpoint != "" {
		t.personalValue("Endpoint", t.Style("ipv6", personal.Endpoint))
	}
	if personal.Method != "" {
		t.personalValue("Method", personal.Method)
		fmt.Fprintln(t.Out, "      Run: 6project vpn link")
	}
	if personal.Detail != "" {
		t.personalValue("Detail", personal.Detail)
	}
	if personal.Output != "" {
		for _, line := range strings.Split(personal.Output, "\n") {
			t.WriteWrapped("      ", line, t.Width-6)
		}
	}
}

func (t *Theme) personalValue(key, value string) {
	if t.Width < 60 {
		fmt.Fprintf(t.Out, "    %s\n", t.Style("muted", key))
		t.WriteWrapped("      ", value, t.Width-6)
		return
	}
	label := t.Style("muted", key)
	if lipgloss.Width(value)+lipgloss.Width(key)+8 > t.Width {
		fmt.Fprintf(t.Out, "    %s\n", label)
		t.WriteWrapped("      ", value, t.Width-6)
		return
	}
	fmt.Fprintf(t.Out, "    %s  %s\n", label+strings.Repeat(" ", max(0, 12-len(key))), value)
}
