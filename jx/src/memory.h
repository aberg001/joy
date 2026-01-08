
#pragma once


#if sizeof(long long) > sizeof(long)
#define FULL_LONG long long
#else
#define FULL_LONG long
#endif

#define ENTRY_SIZE (sizeof(Entry))
#define LONG_BYTES (sizeof(FULL_LONG))
#define LONG_BITS (LONG_SIZE * 8)

#define INITIAL_ENTRIES 1024
#define INITIAL_BITS 10

namespace jx {

  struct Sequence;

  union Entry {
    FULL_LONG num;
    struct {
      HALF_LONG a;
      HALF_LONG b;
    } pair;
    double fp;
    void *ptr;
    Seequence *seq;
  };

  enum Tag {
    num = 0,
    sequence,
    fp,
    string,
    short_string,
    character,
    pair,
    object,
    NUM_TAGS
  };

  struct Bit_Array {
    int length;
    int entries;
    FULL_LONG *data;

    Bit_Array(const int length, const int entries);
    ~Bit_Array();

    void resize(const int length, const int entries);
    long get(const int entry);
    void set(const int entry, long value);
  };

  struct Tag_Array {
    int length;
    int entries;
    Bit_Array *data;

    Tag_Array(cont int length, const int entries);
    ~Tag_Array();

    void expand(const int entries);
    void resize(const int length);
    int max_tag();
    tag get(const int entry);
    tag set(const int entry, tag value);
  };

  struct Box {
    Entry data;
    Tag tag;

    Box(Entry data, Tag tag);
  };

  struct Sequence {
    int length;
    int start, end;
    Bit_Array *entries;

    void push(Box &boxed_value);
    Box pop(void);

    void shift(Box &boxed_value);
    Box unshift(void);

  };
  
  struct Entries { 
    int entries;
    entry *data;
    tag_array *tags;

    boxes(const int length);
    ~boxes();

    void resize(const int entries);
    box get(const int entry);
    void set(const int entry, box box);
  };

  struct State {
    Entries entries(INITIAL_ENTRIES);
    Sequence program_stack();
    Sequence data_stack();
  };

  struct TwoThreeTree {
    Bit_Array node;
    Bit_Array item;

    TwoThreeTree();

  };
};
