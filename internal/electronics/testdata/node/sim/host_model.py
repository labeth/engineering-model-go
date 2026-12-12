# ENGMODEL-OWNER-UNIT: FU-NODE-SIM
# ENGMODEL-SIMULATES: BRD-NODE: U2, PART-EEPROM
"""Host board model of the sensor node: the temperature sensor and the EEPROM
behind the I2C bus of the HAL."""


class SimulatedBus:
    """The I2C bus of the board with its two simulated devices."""

    def __init__(self) -> None:
        self.eeprom = bytearray(256)
        self.raw_temperature = 0x1900

    def read(self, address: int, register: int) -> int:
        """Read one register of the device at the 7-bit address."""
        if address == 0x48:
            return self.raw_temperature
        return self.eeprom[register]
