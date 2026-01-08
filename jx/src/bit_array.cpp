
#include "memory.h"

namespace jx {

  Bit_Array::Bit_Array(const int length, const int entries);
    this.length = length;
    this.entries = entries;

    int bits = this.length * this.entries;
    int longs = bits / LONG_BITS + 1;
    this.data = new FULL_LONG[longs];
  }

  Bit_Array::~Bit_Array() {
    delete[] this.data;
  }

  void Bit_Array::resize(const int length, const int entries) {
    
  }

  long Bit_Array::get(const int entry) {
    if (entry >= this.entries) {
      return -1;
    }
    int startbit = entry * this.length;
    int index = startbit / LONG_BITS;
    int offset = startbit % LONG_BITS;
    FULL_LONG mask = (!0) >> (LONG_BITS - this.length);
    FULL_LONG mask0 = mask << offset;
    FULL_LONG mask1 = mask >> (LONG_BITS - offset);
    
    if (!mask1) {
    } else {
    }
  }

  void Bit_Array::set(const int entry, long value) {
  }

}
