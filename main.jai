#import "Basic";
#import "File";
#import "String";
Map :: #import "Extensions/Hash_Map";

using Map;

BOW_Type :: enum {
    HAM,
    SPAM,
};

main :: () {
    ham: [..] string;
    spam: [..] string;

    hwm: Map.Map(string, int); // Ham Words Map
    swm: Map.Map(string, int); // Spam Words Map
    global_bow: Map.Map(string, int);


    defer array_reset(*ham);
    defer array_reset(*spam);
    defer Map.deinit(*hwm);
    defer Map.deinit(*swm);
    defer Map.deinit(*global_bow);

    print("Naive Bayes\n");
    file, ok := file_open("./coll/SMSSpamCollection");
    if !ok {
        print("[Error] in opening the file.\n");
    }
    defer file_close(*file);
    dta, _ := read_entire_file(file);
    lines := split(dta, "\n");

    for lines {
        if it == "" {
            continue;
        }
        to_lower_in_place(it);

        type := get_type(*it);
        if type == .SPAM {
            array_add(*spam, it);
            line_to_map(*swm, it);

        } else {
            array_add(*ham, it);
            line_to_map(*hwm, it);
        }
        line_to_map(*global_bow, it);
    }
    ham_word_count: int;
    spam_word_count: int;
    global_uniq_word_count: int = 0;

    for itk, itv: hwm {
        print(
            "% [%] \n", itk, itv
        );
        ham_word_count += itk;
    }
    for itk, utv: swm {
        spam_word_count += itk;
    }
    for itk, itv: global_bow {
        global_uniq_word_count += 1;
    }

    print("Total Ham: % \n", ham_word_count);
    print("Total Spam: % \n", spam_word_count);
    print("Total Everything: % \n", global_uniq_word_count);

}

line_to_map :: (mapy: *Map.Map(string, int), line: string) {
    for j: split(line, " ") {
        tok, _ := parse_token(*j);
        found := Map.find(mapy, tok);
        if found != null {
            found.* += 1;
        } else {
            Map.insert(mapy, tok, 1);
        }
    }
}

get_type :: (s: *string) -> BOW_Type {
    type, ok := parse_token(s);
    if !ok {
        print("Parsing failed: % % \n", s, type);
    }
    if type == "ham" {
        return BOW_Type.HAM;
    } else {
        return BOW_Type.SPAM;
    }
}
