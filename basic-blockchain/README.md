
# Basic Blockchain in Go

A simplified implementation of a blockchain data structure built with Go. This project demonstrates the fundamentals of block creation, cryptographic hashing using SHA-256, and the "chain" mechanism that ensures data integrity.


## 🏗 Project Structure
```
.
├── block/
│   └── block.go      # Defines the Block structure and hashing logic
├── blockchain/
│   └── blockchain.go # Manages the chain of blocks and the Genesis block
├── main.go           # The entry point to run the application
└── go.mod            # Go module definition
```
## 🔗 How it Works
A blockchain is essentially a distributed database that maintains a continuously growing list of records. Its security comes from the way blocks are linked.

    1. The Block (block/block.go)
        Each block contains four essential pieces of information:
            Timestamp: When the block was created.
            Data: The actual information being stored (e.g., "Send 1 BTC to Carlos").
            PrevBlockHash: The hash of the block that came before it. This is the "link" in the chain.
            Hash: A unique SHA-256 identifier generated from the three fields above.

            The Hashing Process: The SetHash method takes the block's headers, joins them into a single byte slice, and computes a SHA-256 hash. Because the hash includes the PrevBlockHash, any change to a previous block would change its hash, causing a "break" in all following blocks.

    2. The Blockchain (blockchain/blockchain.go)
        The Blockchain is a struct containing a slice of pointers to Block objects.
            Genesis Block: Every blockchain must start with a hardcoded first block, known as the "Genesis Block," because there is no previous block to reference.
            AddBlock: When adding a new block, the system automatically looks up the hash of the last block in the slice and assigns it as the PrevBlockHash for the new arrival.

    3. Execution (main.go)
        This file initializes the chain, simulates a few transactions, and prints the results to the console to visualize the links.
## 📊 Example Output
When you run the program, you will see the chain in action. Notice how the Hash of one block becomes the Prev. hash of the next:
```
Prev. hash: 
Data: Genesis Block
Hash: 9244aca2...

===========
Prev. hash: 9244aca2...
Data: Send 1 BTC to Carlos
Hash: d7eb2abe...

===========
Prev. hash: d7eb2abe...
Data: Send 2 more BTC to Carlos
Hash: 045adba4...
```