# DSA Practice Questions

This file contains a curated list of Data Structures and Algorithms (DSA) questions to help you prepare for technical interviews. The questions are organized by topic and difficulty.

## Phase 1: The Building Blocks

### Arrays & Strings
- **Two Sum** (Easy): Given an array of integers, return indices of the two numbers such that they add up to a specific target.
- **Valid Palindrome** (Easy): Given a string `s`, determine if it is a palindrome, considering only alphanumeric characters and ignoring cases.
- **Valid Anagram** (Easy): Given two strings `s` and `t`, return `true` if `t` is an anagram of `s`, and `false` otherwise.
- **Contains Duplicate** (Easy): Given an integer array `nums`, return `true` if any value appears at least twice in the array, and return `false` if every element is distinct.
- **Best Time to Buy and Sell Stock** (Easy): You are given an array prices where `prices[i]` is the price of a given stock on the `i`th day. Find the maximum profit you can achieve.
- **Longest Substring Without Repeating Characters** (Medium): Given a string `s`, find the length of the longest substring without repeating characters.
- **Longest Repeating Character Replacement** (Medium): Given a string `s` and an integer `k`, you can choose any character of the string and change it to any other uppercase English character. You can perform this operation at most `k` times. Return the length of the longest substring containing the same letter you can get after performing the operations.
- **Product of Array Except Self** (Medium): Given an integer array `nums`, return an array `answer` such that `answer[i]` is equal to the product of all the elements of `nums` except `nums[i]`.
- **Group Anagrams** (Medium): Given an array of strings `strs`, group the anagrams together.
- **Rotate Image** (Medium): You are given an n x n 2D matrix representing an image, rotate the image by 90 degrees (clockwise).
- **Minimum Window Substring** (Hard): Given two strings `s` and `t`, return the minimum window in `s` which will contain all the characters in `t`.
- **Trapping Rain Water** (Hard): Given `n` non-negative integers representing an elevation map where the width of each bar is 1, compute how much water it can trap after raining.

### Linked Lists
- **Reverse a Linked List** (Easy): Given the `head` of a singly linked list, reverse the list, and return the reversed list.
- **Merge Two Sorted Lists** (Easy): Merge two sorted linked lists and return it as a new sorted list.
- **Detect a Cycle in a Linked List** (Easy): Given `head`, the head of a linked list, determine if the linked list has a cycle in it.
- **Remove Nth Node From End of List** (Medium): Given the `head` of a linked list, remove the `n`th node from the end of the list and return its head.
- **Reorder List** (Medium): You are given the head of a singly linked list. The list can be represented as: `L0 → L1 → … → Ln - 1 → Ln`. Reorder the list to be on the following form: `L0 → Ln → L1 → Ln - 1 → L2 → Ln - 2 → …`
- **Copy List with Random Pointer** (Medium): A linked list is given such that each node contains an additional random pointer which could point to any node in the list or null. Return a deep copy of the list.
- **Merge K Sorted Lists** (Hard): You are given an array of `k` linked-lists `lists`, each linked-list is sorted in ascending order. Merge all the linked-lists into one sorted linked-list and return it.
- **Reverse Nodes in k-Group** (Hard): Given a linked list, reverse the nodes of a linked list `k` at a time and return its modified list.

## Phase 2: Core Data Structures

### Stacks & Queues
- **Valid Parentheses** (Easy): Given a string `s` containing just the characters `(`, `)`, `{`, `}`, `[` and `]`, determine if the input string is valid.
- **Min Stack** (Easy): Design a stack that supports push, pop, top, and retrieving the minimum element in constant time.
- **Daily Temperatures** (Medium): Given a list of daily temperatures `T`, return a list such that, for each day in the input, tells you how many days you would have to wait until a warmer temperature.
- **Generate Parentheses** (Medium): Given `n` pairs of parentheses, write a function to generate all combinations of well-formed parentheses.
- **Sliding Window Maximum** (Hard): You are given an array of integers `nums`, there is a sliding window of size `k` which is moving from the very left of the array to the very right. You can only see the `k` numbers in the window. Each time the sliding window moves right by one position. Return the max sliding window.

### Trees
- **Invert Binary Tree** (Easy): Given the `root` of a binary tree, invert the tree, and return its root.
- **Maximum Depth of Binary Tree** (Easy): Given the `root` of a binary tree, return its maximum depth.
- **Same Tree** (Easy): Given the roots of two binary trees `p` and `q`, write a function to check if they are the same or not.
- **Subtree of Another Tree** (Easy): Given the roots of two binary trees `root` and `subRoot`, return `true` if there is a subtree of `root` with the same structure and node values of `subRoot` and `false` otherwise.
- **Lowest Common Ancestor of a Binary Search Tree** (Easy): Given a binary search tree (BST), find the lowest common ancestor (LCA) of two given nodes in the BST.
- **Binary Tree Level Order Traversal** (Medium): Given the `root` of a binary tree, return the level order traversal of its nodes' values.
- **Validate Binary Search Tree** (Medium): Given the `root` of a binary tree, determine if it is a valid binary search tree (BST).
- **Kth Smallest Element in a BST** (Medium): Given the `root` of a binary search tree, and an integer `k`, return the `k`th smallest value (1-indexed) of all the values of the nodes in the tree.
- **Construct Binary Tree from Preorder and Inorder Traversal** (Medium): Given two integer arrays `preorder` and `inorder` where `preorder` is the preorder traversal of a binary tree and `inorder` is the inorder traversal of the same tree, construct and return the binary tree.
- **Binary Tree Maximum Path Sum** (Hard): A path in a binary tree is a sequence of nodes where each pair of adjacent nodes in the sequence has an edge connecting them. A node can only appear in the sequence at most once. Note that the path does not need to pass through the root. Given the `root` of a binary tree, return the maximum path sum.
- **Serialize and Deserialize Binary Tree** (Hard): Serialization is the process of converting a data structure or object into a sequence of bits so that it can be stored in a file or memory buffer, or transmitted across a network connection link to be reconstructed later in the same or another computer environment. Design an algorithm to serialize and deserialize a binary tree.

### Heaps
- **K Closest Points to Origin** (Easy): Given an array of `points` where `points[i] = [xi, yi]` represents a point on the X-Y plane and an integer `k`, return the `k` closest points to the origin `(0, 0)`.
- **Top K Frequent Elements** (Medium): Given an integer array `nums` and an integer `k`, return the `k` most frequent elements.
- **Find Median from Data Stream** (Hard): The median is the middle value in an ordered integer list. If the size of the list is even, there is no middle value. So the median is the mean of the two middle values. Design a data structure that supports adding integers and finding the median.

## Phase 3: Advanced Topics

### Backtracking
- **Subsets** (Medium): Given an integer array `nums` of unique elements, return all possible subsets (the power set).
- **Combination Sum** (Medium): Given an array of distinct integers `candidates` and a target integer `target`, return a list of all unique combinations of `candidates` where the chosen numbers sum to `target`.
- **Permutations** (Medium): Given an array `nums` of distinct integers, return all the possible permutations.
- **N-Queens** (Hard): The n-queens puzzle is the problem of placing `n` queens on an `n x n` chessboard such that no two queens attack each other. Given an integer `n`, return all distinct solutions to the n-queens puzzle.

### Tries
- **Implement Trie (Prefix Tree)** (Medium): A trie (pronounced as "try") or prefix tree is a tree data structure used to efficiently store and retrieve keys in a dataset of strings. Implement a Trie with `insert`, `search`, and `startsWith` methods.
- **Design Add and Search Words Data Structure** (Medium): Design a data structure that supports adding new words and finding if a string matches any previously added string.
- **Word Search II** (Hard): Given an `m x n` `board` of characters and a list of strings `words`, return all words on the board. Each word must be constructed from letters of sequentially adjacent cells, where adjacent cells are horizontally or vertically neighboring. The same letter cell may not be used more than once in a word.

### Graphs
- **Number of Islands** (Medium): Given an `m x n` 2D binary grid `grid` which represents a map of '1's (land) and '0's (water), return the number of islands.
- **Clone Graph** (Medium): Given a reference of a node in a connected undirected graph, return a deep copy (clone) of the graph.
- **Course Schedule** (Medium): There are a total of `numCourses` courses you have to take, labeled from `0` to `numCourses - 1`. You are given an array `prerequisites` where `prerequisites[i] = [ai, bi]` indicates that you must take course `bi` first if you want to take course `ai`. Return `true` if you can finish all courses. Otherwise, return `false`.
- **Pacific Atlantic Water Flow** (Medium): You are given an `m x n` integer matrix `heights` representing the height of each unit cell in a continent. The Pacific ocean touches the continent's left and top edges, and the Atlantic ocean touches the continent's right and bottom edges. Water can only flow in four directions (up, down, left, or right) from a cell to another one with height equal or lower. Find the list of grid coordinates where water can flow to both the Pacific and Atlantic oceans.
- **Longest Consecutive Sequence** (Medium): Given an unsorted array of integers `nums`, return the length of the longest consecutive elements sequence.
- **Word Ladder** (Hard): A transformation sequence from word `beginWord` to `endWord` using a dictionary `wordList` is a sequence of words `beginWord -> s1 -> s2 -> ... -> sk` such that every adjacent pair of words differs by a single letter. Given two words, `beginWord` and `endWord`, and a dictionary `wordList`, return the number of words in the shortest transformation sequence from `beginWord` to `endWord`, or `0` if no such sequence exists.
- **Alien Dictionary** (Hard): There is a new alien language that uses the English alphabet. However, the order among the letters is unknown to you. You are given a list of strings `words` from the alien language's dictionary, where the strings in `words` are sorted lexicographically by the rules of this new language. Derive the order of letters in this language.

### Dynamic Programming
- **Climbing Stairs** (Easy): You are climbing a staircase. It takes `n` steps to reach the top. Each time you can either climb 1 or 2 steps. In how many distinct ways can you climb to the top?
- **House Robber** (Medium): You are a professional robber planning to rob houses along a street. Each house has a certain amount of money stashed, the only constraint stopping you from robbing each of them is that adjacent houses have security systems connected and it will automatically contact the police if two adjacent houses were broken into on the same night. Given an integer array `nums` representing the amount of money of each house, return the maximum amount of money you can rob tonight without alerting the police.
- **Coin Change** (Medium): You are given an integer array `coins` representing coins of different denominations and an integer `amount` representing a total amount of money. Return the fewest number of coins that you need to make up that amount.
- **Longest Increasing Subsequence** (Medium): Given an integer array `nums`, return the length of the longest strictly increasing subsequence.
- **Word Break** (Medium): Given a string `s` and a dictionary of strings `wordDict`, return `true` if `s` can be segmented into a space-separated sequence of one or more dictionary words.
- **Edit Distance** (Hard): Given two strings `word1` and `word2`, return the minimum number of operations required to convert `word1` to `word2`. You have the following three operations permitted on a word: insert a character, delete a character, and replace a character.
- **Burst Balloons** (Hard): You are given `n` balloons, indexed from `0` to `n - 1`. Each balloon is painted with a number on it represented by an array `nums`. You are asked to burst all the balloons. If you burst the `i`th balloon, you will get `nums[i - 1] * nums[i] * nums[i + 1]` coins. If `i - 1` or `i + 1` goes out of bounds of the array, then treat it as if there is a balloon with a `1` painted on it. Return the maximum coins you can collect by bursting the balloons wisely.
