# Call tree

Edges: solid = resolved, `?` = guessed by name, `??` = ambiguous, grey = unresolved or library.

| Entry point | Functions | Cut off |
|---|---:|---:|
| [`cmd/knowledge-service/main.go::main`](#cmdknowledge-servicemaingomain) | 80 | 28 |
| [`cmd/knowledge/main.go::main`](#cmdknowledgemaingomain) | 73 | 6 |

## `cmd/knowledge-service/main.go::main`

80 functions, 117 calls, 28 cut off by limits

```mermaid
flowchart LR
  subgraph g0["cmd/knowledge-service/main.go"]
    n0["main<br/><small>cmd/knowledge-service/main.go:30</small>"]
    n1["env<br/><small>cmd/knowledge-service/main.go:240</small>"]
    n2["logLevel<br/><small>cmd/knowledge-service/main.go:247</small>"]
    n3["runHTTP<br/><small>cmd/knowledge-service/main.go:148</small>"]
    n21["bearerAuth<br/><small>cmd/knowledge-service/main.go:225</small>"]
    n22["withTimeout<br/><small>cmd/knowledge-service/main.go:215</small>"]
  end
  subgraph g1["internal/config/config.go"]
    n4["ApplyForExecutable<br/><small>internal/config/config.go:82</small>"]
    n5["Mounts<br/><small>internal/config/config.go:137</small>"]
    n25["Apply<br/><small>internal/config/config.go:45</small>"]
    n26["Root<br/><small>internal/config/config.go:31</small>"]
    n27["isDir<br/><small>internal/config/config.go:125</small>"]
    n28["validMountName<br/><small>internal/config/config.go:168</small>"]
    n48["readEnvFile<br/><small>internal/config/config.go:97</small>"]
  end
  subgraph g2["internal/embed/ollama.go"]
    n6["NewOllamaProvider<br/><small>internal/embed/ollama.go:28</small>"]
    n7["OllamaProvider.Dims<br/><small>internal/embed/ollama.go:44</small>"]
    n29["OllamaProvider.embedWith<br/><small>internal/embed/ollama.go:51</small>"]
    n67["OllamaProvider.Embed<br/><small>internal/embed/ollama.go:47</small>"]
  end
  subgraph g3["internal/gitsync/gitsync.go"]
    n8["New<br/><small>internal/gitsync/gitsync.go:35</small>"]
    n9["Syncer.Branch<br/><small>internal/gitsync/gitsync.go:57</small>"]
    n30["Syncer.git<br/><small>internal/gitsync/gitsync.go:101</small>"]
    n33["Syncer.Commit<br/><small>internal/gitsync/gitsync.go:61</small>"]
  end
  subgraph g4["internal/lock/lock.go"]
    n10["Acquire<br/><small>internal/lock/lock.go:24</small>"]
    n31["acquire<br/><small>internal/lock/lock.go:28</small>"]
  end
  subgraph g5["internal/store/ingest.go"]
    n11["Ingest<br/><small>internal/store/ingest.go:35</small>"]
    n34["ingestDoc<br/><small>internal/store/ingest.go:129</small>"]
    n35["loadDocs<br/><small>internal/store/ingest.go:238</small>"]
    n51["buildDoc<br/><small>internal/store/ingest.go:202</small>"]
  end
  subgraph g6["internal/store/store.go"]
    n12["Open<br/><small>internal/store/store.go:210</small>"]
    n13["Store.SetMaxConns<br/><small>internal/store/store.go:299</small>"]
    n14["Store.SetProvider<br/><small>internal/store/store.go:262</small>"]
    n15["Store.SetTFIDFDims<br/><small>internal/store/store.go:292</small>"]
    n36["Store.DeleteDocument<br/><small>internal/store/store.go:572</small>"]
    n37["Store.bumpGeneration<br/><small>internal/store/store.go:72</small>"]
    n38["Store.rebuildVocabAndVectors<br/><small>internal/store/store.go:362</small>"]
    n39["Store.generation<br/><small>internal/store/store.go:84</small>"]
    n40["Store.reloadIDF<br/><small>internal/store/store.go:332</small>"]
    n41["migrateToV2<br/><small>internal/store/store.go:173</small>"]
    n42["migrateToV3<br/><small>internal/store/store.go:187</small>"]
    n43["Store.setMeta<br/><small>internal/store/store.go:201</small>"]
    n52["Store.invalidateVecs<br/><small>internal/store/store.go:528</small>"]
    n56["Store.vectorizeChunk<br/><small>internal/store/store.go:304</small>"]
    n57["isDupColumnErr<br/><small>internal/store/store.go:166</small>"]
  end
  subgraph g7["mcp/server.go"]
    n16["NewServer<br/><small>mcp/server.go:115</small>"]
    n17["Server.EnableGitSync<br/><small>mcp/server.go:58</small>"]
    n18["Server.Run<br/><small>mcp/server.go:126</small>"]
    n19["Server.SetMounts<br/><small>mcp/server.go:39</small>"]
    n20["Server.Wait<br/><small>mcp/server.go:62</small>"]
    n23["OpenAITools<br/><small>mcp/server.go:161</small>"]
    n24["Server.HandleRequest<br/><small>mcp/server.go:148</small>"]
    n44["Server.handle<br/><small>mcp/server.go:207</small>"]
    n46["toolsList<br/><small>mcp/server.go:250</small>"]
    n47["Server.replyErr<br/><small>mcp/server.go:201</small>"]
    n58["Server.handleToolCall<br/><small>mcp/server.go:376</small>"]
    n59["Server.reply<br/><small>mcp/server.go:197</small>"]
    n60["negotiateVersion<br/><small>mcp/server.go:1001</small>"]
    n68["Server.toolDelete<br/><small>mcp/server.go:780</small>"]
    n69["Server.toolGetTool<br/><small>mcp/server.go:855</small>"]
    n70["Server.toolList<br/><small>mcp/server.go:733</small>"]
    n71["Server.toolRead<br/><small>mcp/server.go:456</small>"]
    n72["Server.toolSearch<br/><small>mcp/server.go:407</small>"]
    n73["Server.toolWrite<br/><small>mcp/server.go:560</small>"]
  end
  subgraph g8["internal/cache/cache.go"]
    n32["LRU.Purge<br/><small>internal/cache/cache.go:60</small>"]
    n45["LRU.Get<br/><small>internal/cache/cache.go:29</small>"]
    n49["LRU.Set<br/><small>internal/cache/cache.go:41</small>"]
  end
  subgraph g9["internal/embed/embed.go"]
    n50["Normalize<br/><small>internal/embed/embed.go:151</small>"]
    n53["SmoothedIDF<br/><small>internal/embed/embed.go:109</small>"]
    n54["ToBytes<br/><small>internal/embed/embed.go:167</small>"]
    n55["Tokenize<br/><small>internal/embed/embed.go:72</small>"]
    n65["TermFreq<br/><small>internal/embed/embed.go:92</small>"]
    n66["Vectorize<br/><small>internal/embed/embed.go:115</small>"]
    n79["hashTerm<br/><small>internal/embed/embed.go:193</small>"]
  end
  subgraph g10["internal/chunker/chunker.go"]
    n61["FreshnessOf<br/><small>internal/chunker/chunker.go:136</small>"]
    n62["Split<br/><small>internal/chunker/chunker.go:31</small>"]
    n63["Tags<br/><small>internal/chunker/chunker.go:172</small>"]
    n74["frontmatterBlock<br/><small>internal/chunker/chunker.go:105</small>"]
    n75["isFence<br/><small>internal/chunker/chunker.go:193</small>"]
    n76["splitLarge<br/><small>internal/chunker/chunker.go:200</small>"]
    n77["stripFrontmatter<br/><small>internal/chunker/chunker.go:97</small>"]
  end
  subgraph g11["internal/store/freshness.go"]
    n64["pinDate<br/><small>internal/store/freshness.go:88</small>"]
    n78["readVerifiedAt<br/><small>internal/store/freshness.go:100</small>"]
  end
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
  n0 -.->|?| n7
  n0 --> n8
  n0 -.->|?| n9
  n0 --> n10
  n0 --> n11
  n0 --> n12
  n0 -.->|?| n13
  n0 -.->|?| n14
  n0 -.->|?| n15
  n0 --> n16
  n0 -.->|?| n17
  n0 -.->|?| n18
  n0 -.->|?| n19
  n0 -.->|?| n20
  n3 --> n21
  n3 --> n1
  n3 --> n22
  n3 --> n23
  n3 -.->|?| n24
  n4 --> n25
  n4 --> n26
  n5 --> n27
  n5 --> n28
  n6 -.->|?| n29
  n8 -.->|?| n30
  n10 --> n31
  n11 -.->|?| n32
  n11 -.->|?| n33
  n11 --> n34
  n11 --> n35
  n11 -.->|?| n36
  n11 -.->|?| n37
  n11 -.->|?| n38
  n12 -.->|?| n39
  n12 -.->|?| n40
  n12 --> n41
  n12 --> n42
  n14 -.->|?| n7
  n14 --> n43
  n18 --> n44
  n21 -.->|?| n45
  n23 --> n46
  n24 --> n44
  n24 --> n47
  n25 --> n27
  n25 --> n48
  n29 -.->|?| n49
  n29 --> n50
  n30 -.->|?| n18
  n33 --> n30
  n35 --> n51
  n36 -.->|?| n32
  n36 -.->|?| n33
  n36 --> n37
  n36 --> n52
  n38 --> n53
  n38 --> n54
  n38 --> n55
  n38 -.->|?| n7
  n38 -.->|?| n33
  n38 --> n43
  n38 --> n56
  n41 --> n57
  n42 --> n57
  n44 --> n58
  n44 --> n59
  n44 --> n47
  n44 --> n60
  n44 --> n46
  n51 --> n61
  n51 --> n62
  n51 --> n63
  n51 --> n64
  n56 --> n65
  n56 --> n55
  n56 --> n66
  n56 -.->|?| n67
  n58 --> n47
  n58 --> n68
  n58 --> n69
  n58 --> n70
  n58 --> n71
  n58 --> n72
  n58 --> n73
  n61 --> n74
  n62 --> n75
  n62 --> n76
  n62 --> n77
  n63 --> n74
  n64 --> n78
  n66 --> n50
  n66 --> n79
  n67 --> n29
  n68 --> n10
  n68 -.->|?| n36
  n68 --> n59
  n68 --> n47
  n69 --> n62
  n69 --> n59
  n69 --> n47
  n70 --> n59
  n70 --> n47
  n71 --> n62
  n71 --> n59
  n71 --> n47
  n72 --> n59
  n72 --> n47
  n73 --> n10
  n73 --> n59
  n73 --> n47
  n77 --> n74
  t0["+5 more"]:::faint
  n68 -.- t0
  t1["+5 more"]:::faint
  n69 -.- t1
  t2["+1 more"]:::faint
  n70 -.- t2
  t3["+3 more"]:::faint
  n71 -.- t3
  t4["+5 more"]:::faint
  n72 -.- t4
  t5["+8 more"]:::faint
  n73 -.- t5
  t6["+1 more"]:::faint
  n76 -.- t6
  classDef faint fill:#eee,stroke:#bbb,color:#777
```

## `cmd/knowledge/main.go::main`

73 functions, 103 calls, 6 cut off by limits

```mermaid
flowchart LR
  subgraph g0["cmd/knowledge/main.go"]
    n0["main<br/><small>cmd/knowledge/main.go:14</small>"]
    n1["applyEmbedConfig<br/><small>cmd/knowledge/main.go:48</small>"]
    n2["doGaps<br/><small>cmd/knowledge/main.go:88</small>"]
    n3["doIngest<br/><small>cmd/knowledge/main.go:67</small>"]
    n4["doSearch<br/><small>cmd/knowledge/main.go:103</small>"]
    n5["fatalf<br/><small>cmd/knowledge/main.go:148</small>"]
    n6["getenv<br/><small>cmd/knowledge/main.go:141</small>"]
    n7["usage<br/><small>cmd/knowledge/main.go:133</small>"]
  end
  subgraph g1["internal/config/config.go"]
    n8["ApplyForExecutable<br/><small>internal/config/config.go:82</small>"]
    n15["Mounts<br/><small>internal/config/config.go:137</small>"]
    n18["Apply<br/><small>internal/config/config.go:45</small>"]
    n19["Root<br/><small>internal/config/config.go:31</small>"]
    n26["isDir<br/><small>internal/config/config.go:125</small>"]
    n27["validMountName<br/><small>internal/config/config.go:168</small>"]
    n41["readEnvFile<br/><small>internal/config/config.go:97</small>"]
  end
  subgraph g2["internal/store/store.go"]
    n9["Open<br/><small>internal/store/store.go:210</small>"]
    n12["Store.SetProvider<br/><small>internal/store/store.go:262</small>"]
    n13["Store.SetTFIDFDims<br/><small>internal/store/store.go:292</small>"]
    n20["Store.generation<br/><small>internal/store/store.go:84</small>"]
    n21["Store.reloadIDF<br/><small>internal/store/store.go:332</small>"]
    n22["migrateToV2<br/><small>internal/store/store.go:173</small>"]
    n23["migrateToV3<br/><small>internal/store/store.go:187</small>"]
    n25["Store.setMeta<br/><small>internal/store/store.go:201</small>"]
    n32["Store.DeleteDocument<br/><small>internal/store/store.go:572</small>"]
    n33["Store.bumpGeneration<br/><small>internal/store/store.go:72</small>"]
    n34["Store.rebuildVocabAndVectors<br/><small>internal/store/store.go:362</small>"]
    n40["Store.syncGeneration<br/><small>internal/store/store.go:92</small>"]
    n42["isDupColumnErr<br/><small>internal/store/store.go:166</small>"]
    n46["Store.invalidateVecs<br/><small>internal/store/store.go:528</small>"]
    n50["Store.vectorizeChunk<br/><small>internal/store/store.go:304</small>"]
    n59["Store.LoadVecs<br/><small>internal/store/store.go:488</small>"]
  end
  subgraph g3["internal/embed/ollama.go"]
    n10["NewOllamaProvider<br/><small>internal/embed/ollama.go:28</small>"]
    n11["OllamaProvider.Dims<br/><small>internal/embed/ollama.go:44</small>"]
    n24["OllamaProvider.embedWith<br/><small>internal/embed/ollama.go:51</small>"]
    n58["OllamaProvider.Embed<br/><small>internal/embed/ollama.go:47</small>"]
  end
  subgraph g4["internal/store/freshness.go"]
    n14["Store.Gaps<br/><small>internal/store/freshness.go:67</small>"]
    n64["pinDate<br/><small>internal/store/freshness.go:88</small>"]
    n72["readVerifiedAt<br/><small>internal/store/freshness.go:100</small>"]
  end
  subgraph g5["internal/store/ingest.go"]
    n16["Ingest<br/><small>internal/store/ingest.go:35</small>"]
    n30["ingestDoc<br/><small>internal/store/ingest.go:129</small>"]
    n31["loadDocs<br/><small>internal/store/ingest.go:238</small>"]
    n45["buildDoc<br/><small>internal/store/ingest.go:202</small>"]
  end
  subgraph g6["internal/store/search.go"]
    n17["Search<br/><small>internal/store/search.go:28</small>"]
    n37["ftsSearch<br/><small>internal/store/search.go:65</small>"]
    n38["rrfMerge<br/><small>internal/store/search.go:214</small>"]
    n39["vectorSearch<br/><small>internal/store/search.go:148</small>"]
    n52["buildFTSQuery<br/><small>internal/store/search.go:260</small>"]
    n53["runFTSQuery<br/><small>internal/store/search.go:115</small>"]
    n54["termCoverage<br/><small>internal/store/search.go:98</small>"]
  end
  subgraph g7["internal/cache/cache.go"]
    n28["LRU.Purge<br/><small>internal/cache/cache.go:60</small>"]
    n35["LRU.Get<br/><small>internal/cache/cache.go:29</small>"]
    n36["LRU.Set<br/><small>internal/cache/cache.go:41</small>"]
  end
  subgraph g8["internal/gitsync/gitsync.go"]
    n29["Syncer.Commit<br/><small>internal/gitsync/gitsync.go:61</small>"]
    n44["Syncer.git<br/><small>internal/gitsync/gitsync.go:101</small>"]
  end
  subgraph g9["internal/embed/embed.go"]
    n43["Normalize<br/><small>internal/embed/embed.go:151</small>"]
    n47["SmoothedIDF<br/><small>internal/embed/embed.go:109</small>"]
    n48["ToBytes<br/><small>internal/embed/embed.go:167</small>"]
    n49["Tokenize<br/><small>internal/embed/embed.go:72</small>"]
    n51["TokenizeRaw<br/><small>internal/embed/embed.go:56</small>"]
    n55["CosineSim<br/><small>internal/embed/embed.go:139</small>"]
    n56["TermFreq<br/><small>internal/embed/embed.go:92</small>"]
    n57["Vectorize<br/><small>internal/embed/embed.go:115</small>"]
    n65["hashTerm<br/><small>internal/embed/embed.go:193</small>"]
    n66["FromBytes<br/><small>internal/embed/embed.go:181</small>"]
  end
  subgraph g10["mcp/server.go"]
    n60["Server.Run<br/><small>mcp/server.go:126</small>"]
    n67["Server.handle<br/><small>mcp/server.go:207</small>"]
  end
  subgraph g11["internal/chunker/chunker.go"]
    n61["FreshnessOf<br/><small>internal/chunker/chunker.go:136</small>"]
    n62["Split<br/><small>internal/chunker/chunker.go:31</small>"]
    n63["Tags<br/><small>internal/chunker/chunker.go:172</small>"]
    n68["frontmatterBlock<br/><small>internal/chunker/chunker.go:105</small>"]
    n69["isFence<br/><small>internal/chunker/chunker.go:193</small>"]
    n70["splitLarge<br/><small>internal/chunker/chunker.go:200</small>"]
    n71["stripFrontmatter<br/><small>internal/chunker/chunker.go:97</small>"]
  end
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
  n0 --> n7
  n0 --> n8
  n0 --> n9
  n1 --> n6
  n1 --> n10
  n1 -.->|?| n11
  n1 -.->|?| n12
  n1 -.->|?| n13
  n2 --> n5
  n2 -.->|?| n14
  n3 --> n5
  n3 --> n6
  n3 --> n15
  n3 --> n16
  n4 --> n5
  n4 --> n17
  n8 --> n18
  n8 --> n19
  n9 -.->|?| n20
  n9 -.->|?| n21
  n9 --> n22
  n9 --> n23
  n10 -.->|?| n24
  n12 -.->|?| n11
  n12 --> n25
  n15 --> n26
  n15 --> n27
  n16 -.->|?| n28
  n16 -.->|?| n29
  n16 --> n30
  n16 --> n31
  n16 -.->|?| n32
  n16 -.->|?| n33
  n16 -.->|?| n34
  n17 -.->|?| n35
  n17 -.->|?| n36
  n17 --> n37
  n17 --> n38
  n17 --> n39
  n17 -.->|?| n40
  n18 --> n26
  n18 --> n41
  n22 --> n42
  n23 --> n42
  n24 -.->|?| n36
  n24 --> n43
  n29 --> n44
  n31 --> n45
  n32 -.->|?| n28
  n32 -.->|?| n29
  n32 --> n33
  n32 --> n46
  n34 --> n47
  n34 --> n48
  n34 --> n49
  n34 -.->|?| n11
  n34 -.->|?| n29
  n34 --> n25
  n34 --> n50
  n37 --> n51
  n37 --> n52
  n37 --> n53
  n37 --> n54
  n39 --> n55
  n39 --> n47
  n39 --> n56
  n39 --> n49
  n39 --> n57
  n39 -.->|?| n58
  n39 -.->|?| n59
  n40 -.->|?| n28
  n40 --> n20
  n40 --> n21
  n44 -.->|?| n60
  n45 --> n61
  n45 --> n62
  n45 --> n63
  n45 --> n64
  n50 --> n56
  n50 --> n49
  n50 --> n57
  n50 -.->|?| n58
  n52 --> n49
  n52 --> n51
  n54 --> n51
  n57 --> n43
  n57 --> n65
  n58 --> n24
  n59 --> n66
  n60 --> n67
  n61 --> n68
  n62 --> n69
  n62 --> n70
  n62 --> n71
  n63 --> n68
  n64 --> n72
  n71 --> n68
  t0["+5 more"]:::faint
  n67 -.- t0
  t1["+1 more"]:::faint
  n70 -.- t1
  classDef faint fill:#eee,stroke:#bbb,color:#777
```
