# Go File Search 

1. Argument Parsing
The program expects a directory path as a command-line argument.

If no argument is provided, it prints usage instructions and exits.

2. Channel & WaitGroup Setup
Three key components are initialized:

files (channel): Used to send file paths to worker goroutines.

results (channel): Used to collect matching file paths.

wg (WaitGroup): Tracks active worker goroutines.

3. Start Worker Goroutines
The program launches 10 worker goroutines using searchWorker, each waiting for file paths on the files channel.

4. Walk the Directory
A separate goroutine traverses the given directory using filepath.Walk, sending each file path to the files channel.

When traversal is complete, it closes the files channel, signaling workers that no more files will be sent.

5. Workers Process Files
Each searchWorker goroutine:

Reads file paths from the files channel.

Calls containsMatch() to check for "hello world" (case insensitive).

If a match is found, the file path is sent to the results channel.

Continues processing until files is closed.

When done, it signals wg.Done().

6. Collect Results
A separate goroutine waits for all workers to finish (wg.Wait()), then closes the results channel.

7. Print Matching Files
The main function listens on results and prints any files that matched.

Flow Summary
Main thread starts 10 worker goroutines.

Directory walker goroutine sends file paths to files channel.

Workers concurrently process files.

If a file contains "hello world", it’s sent to results.

When all files are processed, results is closed.

Main thread prints all matching file paths.

This design ensures efficient parallel processing of files while minimizing resource contention.
