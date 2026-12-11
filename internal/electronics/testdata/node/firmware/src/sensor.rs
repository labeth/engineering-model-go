// ENGMODEL-OWNER-UNIT: FU-SENSING

// ENGMODEL-LINKS: HWIF-HOST-I2C
// TRLC-LINKS: REQ-NODE-001
pub fn read_temperature(raw: u16) -> i32 {
    i32::from(raw >> 4) * 625 / 100
}
