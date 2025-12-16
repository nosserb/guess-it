#!/usr/bin/env python3
import sys
import subprocess

def evaluate_dataset(dataset_num):
    dataset_path = f"data_sets/{dataset_num}/1.txt"
    
    try:
        with open(dataset_path, 'r') as f:
            lines = f.readlines()
    except FileNotFoundError:
        print(f"Error: Dataset {dataset_num} not found at {dataset_path}")
        sys.exit(1)
    
    # Read numbers
    numbers = []
    for line in lines:
        try:
            numbers.append(int(line.strip()))
        except ValueError:
            continue
    
    if len(numbers) < 2:
        print("Error: Not enough numbers in dataset")
        sys.exit(1)
    
    # Test prediction on last 500 numbers
    test_count = min(500, len(numbers) - 10)
    correct = 0
    total_range = 0
    
    for i in range(len(numbers) - test_count, len(numbers)):
        # Build history up to current position
        history = numbers[:i]
        actual = numbers[i]
        
        # Run prediction
        history_str = '\n'.join(str(n) for n in history)
        try:
            result = subprocess.run(
                ['./student/solution'],
                input=history_str,
                capture_output=True,
                text=True,
                timeout=2
            )
            output = result.stdout.strip()
            
            # Parse output (format: "min max")
            parts = output.split()
            if len(parts) == 2:
                try:
                    min_val = int(parts[0])
                    max_val = int(parts[1])
                    range_size = max_val - min_val + 1
                    total_range += range_size
                    
                    if min_val <= actual <= max_val:
                        correct += 1
                except ValueError:
                    pass
        except subprocess.TimeoutExpired:
            pass
        except Exception as e:
            pass
    
    accuracy = (correct / test_count * 100) if test_count > 0 else 0
    avg_range = (total_range / test_count) if test_count > 0 else 0
    
    print(f"Dataset {dataset_num}:")
    print(f"  Accuracy: {accuracy:.1f}%")
    print(f"  Average Range Size: {avg_range:.1f}")
    print(f"  Score: {accuracy * 1.2 - avg_range * 0.1:.1f}")
    print()

if __name__ == "__main__":
    if len(sys.argv) > 1:
        dataset_num = int(sys.argv[1])
        evaluate_dataset(dataset_num)
    else:
        for i in range(1, 4):
            evaluate_dataset(i)
