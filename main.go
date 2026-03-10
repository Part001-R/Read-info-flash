package main

import (
	"fmt"
	"log"

	"github.com/google/gousb"
)

func main() {
	ctx := gousb.NewContext()
	defer ctx.Close()

	// Находим USB‑накопители (класс Mass Storage)
	devices, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		for _, config := range desc.Configs {
			for _, iface := range config.Interfaces {
				for _, alt := range iface.AltSettings {
					if alt.Class == gousb.ClassMassStorage {
						return true
					}
				}
			}
		}
		return false
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		for _, device := range devices {
			device.Close()
		}
	}()

	for _, device := range devices {
		desc := device.Desc
		fmt.Printf("VID: %04x, PID: %04x\n", desc.Vendor, desc.Product)

		// Получение информацию о производителе
		if manufacturer, err := device.Manufacturer(); err == nil {
			fmt.Printf("Manufacturer: %s\n", manufacturer)
		} else {
			fmt.Println("Manufacturer: unknown")
		}

		// Получение названия продукта
		if product, err := device.Product(); err == nil {
			fmt.Printf("Product: %s\n", product)
		} else {
			fmt.Println("Product: unknown")
		}

		// Получение серийного номера (если есть)
		serial, err := device.SerialNumber()
		if err == nil && serial != "" {
			fmt.Printf("Serial Number: %s\n", serial)
		} else {
			fmt.Println("Serial Number: not available")
		}

		// Вывод дополнительной информацию из дескрипторов
		printDeviceDetails(device)
	}
}

// Функция для вывода подробной информации о устройстве
func printDeviceDetails(device *gousb.Device) {
	desc := device.Desc

	fmt.Printf("  Vendor ID: 0x%04x\n", desc.Vendor)
	fmt.Printf("  Product ID: 0x%04x\n", desc.Product)

	// Информация о конфигурациях
	for i, config := range desc.Configs {
		fmt.Printf("  Configuration %d:\n", i+1)
		fmt.Printf("    Max Power: %d mA\n", config.MaxPower*2) // в мА

		// Информация об интерфейсах
		for j, iface := range config.Interfaces {
			for k, alt := range iface.AltSettings {
				fmt.Printf("    Interface %d, Alt Setting %d:\n", j, k)
				fmt.Printf("      Interface Class: %d (%s)\n", alt.Class, classToString(alt.Class))
				fmt.Printf("      Interface Subclass: %d\n", alt.SubClass)
				fmt.Printf("      Interface Protocol: %d\n", alt.Protocol)

				// Вывод информации о конечных точках
				for l, endpoint := range alt.Endpoints {
					direction := "OUT"
					if endpoint.Direction == gousb.EndpointDirectionIn {
						direction = "IN"
					}
					fmt.Printf("      Endpoint %d: 0x%02x, Direction: %s, Max Packet: %d\n",
						l, endpoint.Address, direction, endpoint.MaxPacketSize)
				}
			}
		}
	}
}

// Вспомогательная функция для преобразования кода класса в читаемое имя
func classToString(class gousb.Class) string {
	switch class {
	case gousb.ClassAudio:
		return "Audio"
	case gousb.ClassHID:
		return "HID"
	case gousb.ClassPrinter:
		return "Printer"
	case gousb.ClassMassStorage:
		return "Mass Storage"
	case gousb.ClassHub:
		return "Hub"
	case gousb.ClassData:
		return "Data"
	default:
		return "Unknown"
	}
}
