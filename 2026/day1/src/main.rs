use std::collections::HashMap;
use std::fs::File;
use std::io::prelude::*;
use std::path::Path;

fn main() {
    let path = Path::new("input.txt");
    let mut file = File::open(path).expect("couldn't open file!");

    let mut file_contents = String::new();
    file.read_to_string(&mut file_contents)
        .expect("couldn't read file!");

    let mut freq: HashMap<i32, i32> = HashMap::new();
    for line in file_contents.trim().lines() {
        let id: i32 = line.trim().parse().expect("not a valid integer");
        *freq.entry(id).or_insert(0) += 1;
    }

    let mut sorted_ids: Vec<_> = freq.into_iter().collect();
    sorted_ids.sort_by_key(|a| std::cmp::Reverse(a.1));

    let part_one: i32 = sorted_ids.iter().take(3).map(|pair| pair.0).product();
    println!("answer for part1: {part_one}");

    let part_two: i32 = sorted_ids.iter().rev().take(3).map(|pair| pair.0).product();
    println!("answer for part2: {part_two}");
}
