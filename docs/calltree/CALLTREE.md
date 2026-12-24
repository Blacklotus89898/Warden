# Call tree

Edges: solid = resolved, `?` = guessed by name, `??` = ambiguous, grey = unresolved or library.

| Entry point | Functions | Cut off |
|---|---:|---:|
| [`cmd/warden-demo/main.go::main`](#cmdwarden-demomaingomain) | 80 | 55 |
| [`main.go::main`](#maingomain) | 80 | 55 |

## `cmd/warden-demo/main.go::main`

80 functions, 140 calls, 55 cut off by limits

```mermaid
flowchart LR
  subgraph g0["cmd/warden-demo/main.go"]
    n0["main<br/><small>cmd/warden-demo/main.go:40</small>"]
    n1["fail<br/><small>cmd/warden-demo/main.go:151</small>"]
    n2["seed<br/><small>cmd/warden-demo/main.go:96</small>"]
  end
  subgraph g1["internal/demo/demo.go"]
    n3["Credentials<br/><small>internal/demo/demo.go:519</small>"]
    n4["New<br/><small>internal/demo/demo.go:66</small>"]
    n55["Source.GetJSON<br/><small>internal/demo/demo.go:83</small>"]
    n56["Source.Query<br/><small>internal/demo/demo.go:335</small>"]
    n63["Source.QueryRange<br/><small>internal/demo/demo.go:414</small>"]
    n78["Source.Fetch<br/><small>internal/demo/demo.go:470</small>"]
  end
  subgraph g2["internal/demo/kb.go"]
    n5["WriteKB<br/><small>internal/demo/kb.go:18</small>"]
  end
  subgraph g3["internal/journal/journal.go"]
    n6["Open<br/><small>internal/journal/journal.go:55</small>"]
    n10["Journal.ByRef<br/><small>internal/journal/journal.go:116</small>"]
    n11["Journal.Counts<br/><small>internal/journal/journal.go:129</small>"]
    n12["Journal.List<br/><small>internal/journal/journal.go:101</small>"]
    n23["Journal.query<br/><small>internal/journal/journal.go:147</small>"]
    n33["Journal.Append<br/><small>internal/journal/journal.go:74</small>"]
    n34["Journal.Claim<br/><small>internal/journal/journal.go:92</small>"]
    n35["Journal.CountSince<br/><small>internal/journal/journal.go:121</small>"]
  end
  subgraph g4["internal/server/server.go"]
    n7["Server.Routes<br/><small>internal/server/server.go:369</small>"]
    n8["Server.Start<br/><small>internal/server/server.go:142</small>"]
    n15["Server.Accept<br/><small>internal/server/server.go:187</small>"]
    n16["Server.historyJSON<br/><small>internal/server/server.go:587</small>"]
    n17["Server.mapJSON<br/><small>internal/server/server.go:525</small>"]
    n18["Server.servicesJSON<br/><small>internal/server/server.go:560</small>"]
    n19["writeJSON<br/><small>internal/server/server.go:614</small>"]
    n20["Server.investigate<br/><small>internal/server/server.go:222</small>"]
    n31["Server.now<br/><small>internal/server/server.go:173</small>"]
    n36["Server.cap<br/><small>internal/server/server.go:166</small>"]
    n37["Server.skip<br/><small>internal/server/server.go:180</small>"]
    n38["newID<br/><small>internal/server/server.go:160</small>"]
    n46["Server.digestActions<br/><small>internal/server/server.go:351</small>"]
    n47["Server.hold<br/><small>internal/server/server.go:255</small>"]
    n48["Server.send<br/><small>internal/server/server.go:315</small>"]
    n49["groupKey<br/><small>internal/server/server.go:246</small>"]
  end
  subgraph g5["internal/alert/alert.go"]
    n9["Alert.Name<br/><small>internal/alert/alert.go:44</small>"]
    n32["Alert.Key<br/><small>internal/alert/alert.go:35</small>"]
    n43["Alert.Namespace<br/><small>internal/alert/alert.go:47</small>"]
  end
  subgraph g6["internal/server/console.go"]
    n13["Server.consoleRoutes<br/><small>internal/server/console.go:44</small>"]
    n14["Server.credMetrics<br/><small>internal/server/console.go:424</small>"]
    n28["Server.investigationRows<br/><small>internal/server/console.go:270</small>"]
    n29["Server.signInRequired<br/><small>internal/server/console.go:228</small>"]
    n30["Server.user<br/><small>internal/server/console.go:206</small>"]
    n66["trimUser<br/><small>internal/server/console.go:230</small>"]
  end
  subgraph g7["internal/server/summary.go"]
    n21["Server.summaryLoop<br/><small>internal/server/summary.go:66</small>"]
    n22["Summary.enabled<br/><small>internal/server/summary.go:32</small>"]
    n50["Server.SendSummary<br/><small>internal/server/summary.go:83</small>"]
    n51["Summary.next<br/><small>internal/server/summary.go:57</small>"]
  end
  subgraph g8["internal/console/console.go"]
    n24["Console.Blast<br/><small>internal/console/console.go:423</small>"]
    n25["Console.Timeline<br/><small>internal/console/console.go:117</small>"]
    n26["Console.Traffic<br/><small>internal/console/console.go:351</small>"]
    n52["BlastQueries<br/><small>internal/console/console.go:410</small>"]
    n53["ValidNamespace<br/><small>internal/console/console.go:79</small>"]
    n54["clean<br/><small>internal/console/console.go:112</small>"]
    n59["Console.journalEntries<br/><small>internal/console/console.go:235</small>"]
    n60["Console.now<br/><small>internal/console/console.go:68</small>"]
    n61["short<br/><small>internal/console/console.go:105</small>"]
    n62["TrafficQueries<br/><small>internal/console/console.go:329</small>"]
  end
  subgraph g9["internal/creds/creds.go"]
    n27["Schedule<br/><small>internal/creds/creds.go:90</small>"]
  end
  subgraph g10["internal/services/history.go"]
    n39["Builder.History<br/><small>internal/services/history.go:63</small>"]
    n67["trend<br/><small>internal/services/history.go:114</small>"]
  end
  subgraph g11["internal/statusmap/statusmap.go"]
    n40["Builder.Build<br/><small>internal/statusmap/statusmap.go:177</small>"]
    n41["Map.Attach<br/><small>internal/statusmap/statusmap.go:483</small>"]
    n72["Builder.now<br/><small>internal/statusmap/statusmap.go:160</small>"]
    n73["Map.causes<br/><small>internal/statusmap/statusmap.go:441</small>"]
    n74["appendOnce<br/><small>internal/statusmap/statusmap.go:512</small>"]
    n75["firstLine<br/><small>internal/statusmap/statusmap.go:498</small>"]
    n76["in<br/><small>internal/statusmap/statusmap.go:167</small>"]
    n77["worst<br/><small>internal/statusmap/statusmap.go:61</small>"]
  end
  subgraph g12["internal/services/services.go"]
    n42["Builder.Build<br/><small>internal/services/services.go:160</small>"]
    n68["QueriesFor<br/><small>internal/services/services.go:81</small>"]
  end
  subgraph g13["internal/investigate/digest.go"]
    n44["Bundle.Digest<br/><small>internal/investigate/digest.go:16</small>"]
  end
  subgraph g14["internal/investigate/investigate.go"]
    n45["Investigator.Run<br/><small>internal/investigate/investigate.go:131</small>"]
  end
  subgraph g15["internal/kube/kube.go"]
    n57["Client.GetJSON<br/><small>internal/kube/kube.go:120</small>"]
  end
  subgraph g16["internal/vm/vm.go"]
    n58["Client.Query<br/><small>internal/vm/vm.go:31</small>"]
    n64["Client.QueryRange<br/><small>internal/vm/vm.go:82</small>"]
  end
  subgraph g17["internal/authjwt/authjwt.go"]
    n65["Verifier.Verify<br/><small>internal/authjwt/authjwt.go:88</small>"]
  end
  subgraph g18["internal/door/door.go"]
    n69["Name<br/><small>internal/door/door.go:97</small>"]
    n70["NewResolver<br/><small>internal/door/door.go:33</small>"]
    n71["Resolver.Namespace<br/><small>internal/door/door.go:57</small>"]
  end
  subgraph g19["internal/kuma/kuma.go"]
    n79["Client.Fetch<br/><small>internal/kuma/kuma.go:69</small>"]
  end
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
  n0 --> n7
  n0 --> n8
  n7 -.->|?| n9
  n7 --> n10
  n7 --> n11
  n7 --> n12
  n7 --> n13
  n7 --> n14
  n7 --> n15
  n7 --> n16
  n7 --> n17
  n7 --> n18
  n7 --> n19
  n8 --> n20
  n8 --> n21
  n8 --> n22
  n10 --> n23
  n12 --> n23
  n13 --> n24
  n13 --> n25
  n13 --> n26
  n13 --> n27
  n13 --> n10
  n13 --> n28
  n13 --> n29
  n13 --> n30
  n13 --> n31
  n13 --> n18
  n13 --> n19
  n14 --> n27
  n14 --> n31
  n15 -.->|?| n32
  n15 --> n33
  n15 --> n34
  n15 --> n35
  n15 --> n36
  n15 --> n31
  n15 --> n37
  n15 --> n38
  n16 --> n39
  n17 --> n9
  n17 --> n12
  n17 --> n40
  n17 -.->|?| n41
  n18 --> n42
  n20 --> n9
  n20 --> n43
  n20 -.->|?| n44
  n20 -.->|?| n45
  n20 --> n33
  n20 --> n46
  n20 --> n47
  n20 --> n31
  n20 --> n48
  n20 --> n49
  n21 --> n35
  n21 --> n31
  n21 --> n50
  n21 --> n51
  n24 --> n52
  n24 --> n53
  n24 --> n54
  n24 -.->|??| n55
  n24 -.->|??| n56
  n24 -.->|??| n57
  n24 -.->|??| n58
  n25 --> n59
  n25 --> n60
  n25 --> n53
  n25 --> n54
  n25 --> n61
  n25 -.->|??| n55
  n25 -.->|??| n57
  n26 --> n60
  n26 --> n62
  n26 --> n53
  n26 --> n54
  n26 -.->|??| n63
  n26 -.->|??| n64
  n28 --> n9
  n28 --> n12
  n30 --> n65
  n30 --> n66
  n32 --> n9
  n32 --> n43
  n37 --> n32
  n37 --> n9
  n37 --> n43
  n37 --> n33
  n39 -.->|??| n63
  n39 --> n67
  n39 --> n68
  n39 -.->|??| n64
  n40 -.->|??| n43
  n40 -.->|??| n55
  n40 -.->|??| n56
  n40 --> n69
  n40 --> n70
  n40 -.->|??| n71
  n40 -.->|??| n57
  n40 --> n72
  n40 --> n73
  n40 --> n74
  n40 --> n75
  n40 --> n76
  n40 --> n77
  n40 -.->|??| n58
  n42 -.->|??| n78
  n42 -.->|??| n55
  n42 -.->|??| n56
  n42 --> n70
  n42 -.->|??| n57
  n42 -.->|??| n79
  n42 -.->|??| n58
  n44 -.->|?| n9
  n45 --> n43
  n45 --> n69
  n45 --> n70
  n46 --> n53
  n47 --> n9
  n47 --> n33
  n47 --> n31
  n47 --> n48
  n47 --> n49
  n47 --> n40
  n48 --> n33
  n48 --> n35
  n48 --> n36
  n48 --> n31
  n49 --> n9
  n50 --> n33
  n59 --> n54
  n59 -.->|?| n12
  n74 --> n76
  t0["+5 more"]:::faint
  n42 -.- t0
  t1["+4 more"]:::faint
  n44 -.- t1
  t2["+12 more"]:::faint
  n45 -.- t2
  t3["+2 more"]:::faint
  n46 -.- t3
  t4["+3 more"]:::faint
  n47 -.- t4
  t5["+2 more"]:::faint
  n48 -.- t5
  t6["+2 more"]:::faint
  n50 -.- t6
  t7["+2 more"]:::faint
  n54 -.- t7
  t8["+1 more"]:::faint
  n55 -.- t8
  t9["+4 more"]:::faint
  n56 -.- t9
  t10["+1 more"]:::faint
  n57 -.- t10
  t11["+1 more"]:::faint
  n59 -.- t11
  t12["+3 more"]:::faint
  n63 -.- t12
  t13["+4 more"]:::faint
  n65 -.- t13
  t14["+1 more"]:::faint
  n71 -.- t14
  t15["+1 more"]:::faint
  n77 -.- t15
  t16["+1 more"]:::faint
  n78 -.- t16
  t17["+6 more"]:::faint
  n79 -.- t17
  classDef faint fill:#eee,stroke:#bbb,color:#777
```

## `main.go::main`

80 functions, 141 calls, 55 cut off by limits

```mermaid
flowchart LR
  subgraph g0["main.go"]
    n0["main<br/><small>main.go:40</small>"]
    n8["envOr<br/><small>main.go:163</small>"]
  end
  subgraph g1["internal/creds/creds.go"]
    n1["Load<br/><small>internal/creds/creds.go:49</small>"]
    n9["Parse<br/><small>internal/creds/creds.go:58</small>"]
    n28["Schedule<br/><small>internal/creds/creds.go:90</small>"]
  end
  subgraph g2["internal/journal/journal.go"]
    n2["Journal.Append<br/><small>internal/journal/journal.go:74</small>"]
    n3["Open<br/><small>internal/journal/journal.go:55</small>"]
    n11["Journal.ByRef<br/><small>internal/journal/journal.go:116</small>"]
    n12["Journal.Counts<br/><small>internal/journal/journal.go:129</small>"]
    n13["Journal.List<br/><small>internal/journal/journal.go:101</small>"]
    n24["Journal.query<br/><small>internal/journal/journal.go:147</small>"]
    n34["Journal.Claim<br/><small>internal/journal/journal.go:92</small>"]
    n35["Journal.CountSince<br/><small>internal/journal/journal.go:121</small>"]
  end
  subgraph g3["internal/kube/kube.go"]
    n4["InCluster<br/><small>internal/kube/kube.go:58</small>"]
    n57["Client.GetJSON<br/><small>internal/kube/kube.go:120</small>"]
  end
  subgraph g4["internal/server/server.go"]
    n5["Server.Routes<br/><small>internal/server/server.go:369</small>"]
    n6["Server.Start<br/><small>internal/server/server.go:142</small>"]
    n16["Server.Accept<br/><small>internal/server/server.go:187</small>"]
    n17["Server.historyJSON<br/><small>internal/server/server.go:587</small>"]
    n18["Server.mapJSON<br/><small>internal/server/server.go:525</small>"]
    n19["Server.servicesJSON<br/><small>internal/server/server.go:560</small>"]
    n20["writeJSON<br/><small>internal/server/server.go:614</small>"]
    n21["Server.investigate<br/><small>internal/server/server.go:222</small>"]
    n32["Server.now<br/><small>internal/server/server.go:173</small>"]
    n36["Server.cap<br/><small>internal/server/server.go:166</small>"]
    n37["Server.skip<br/><small>internal/server/server.go:180</small>"]
    n38["newID<br/><small>internal/server/server.go:160</small>"]
    n46["Server.digestActions<br/><small>internal/server/server.go:351</small>"]
    n47["Server.hold<br/><small>internal/server/server.go:255</small>"]
    n48["Server.send<br/><small>internal/server/server.go:315</small>"]
    n49["groupKey<br/><small>internal/server/server.go:246</small>"]
  end
  subgraph g5["internal/server/summary.go"]
    n7["ParseSummaryAt<br/><small>internal/server/summary.go:35</small>"]
    n22["Server.summaryLoop<br/><small>internal/server/summary.go:66</small>"]
    n23["Summary.enabled<br/><small>internal/server/summary.go:32</small>"]
    n50["Server.SendSummary<br/><small>internal/server/summary.go:83</small>"]
    n51["Summary.next<br/><small>internal/server/summary.go:57</small>"]
  end
  subgraph g6["internal/alert/alert.go"]
    n10["Alert.Name<br/><small>internal/alert/alert.go:44</small>"]
    n33["Alert.Key<br/><small>internal/alert/alert.go:35</small>"]
    n43["Alert.Namespace<br/><small>internal/alert/alert.go:47</small>"]
  end
  subgraph g7["internal/server/console.go"]
    n14["Server.consoleRoutes<br/><small>internal/server/console.go:44</small>"]
    n15["Server.credMetrics<br/><small>internal/server/console.go:424</small>"]
    n29["Server.investigationRows<br/><small>internal/server/console.go:270</small>"]
    n30["Server.signInRequired<br/><small>internal/server/console.go:228</small>"]
    n31["Server.user<br/><small>internal/server/console.go:206</small>"]
    n66["trimUser<br/><small>internal/server/console.go:230</small>"]
  end
  subgraph g8["internal/console/console.go"]
    n25["Console.Blast<br/><small>internal/console/console.go:423</small>"]
    n26["Console.Timeline<br/><small>internal/console/console.go:117</small>"]
    n27["Console.Traffic<br/><small>internal/console/console.go:351</small>"]
    n52["BlastQueries<br/><small>internal/console/console.go:410</small>"]
    n53["ValidNamespace<br/><small>internal/console/console.go:79</small>"]
    n54["clean<br/><small>internal/console/console.go:112</small>"]
    n59["Console.journalEntries<br/><small>internal/console/console.go:235</small>"]
    n60["Console.now<br/><small>internal/console/console.go:68</small>"]
    n61["short<br/><small>internal/console/console.go:105</small>"]
    n62["TrafficQueries<br/><small>internal/console/console.go:329</small>"]
  end
  subgraph g9["internal/services/history.go"]
    n39["Builder.History<br/><small>internal/services/history.go:63</small>"]
    n67["trend<br/><small>internal/services/history.go:114</small>"]
  end
  subgraph g10["internal/statusmap/statusmap.go"]
    n40["Builder.Build<br/><small>internal/statusmap/statusmap.go:177</small>"]
    n41["Map.Attach<br/><small>internal/statusmap/statusmap.go:483</small>"]
    n72["Builder.now<br/><small>internal/statusmap/statusmap.go:160</small>"]
    n73["Map.causes<br/><small>internal/statusmap/statusmap.go:441</small>"]
    n74["appendOnce<br/><small>internal/statusmap/statusmap.go:512</small>"]
    n75["firstLine<br/><small>internal/statusmap/statusmap.go:498</small>"]
    n76["in<br/><small>internal/statusmap/statusmap.go:167</small>"]
    n77["worst<br/><small>internal/statusmap/statusmap.go:61</small>"]
  end
  subgraph g11["internal/services/services.go"]
    n42["Builder.Build<br/><small>internal/services/services.go:160</small>"]
    n68["QueriesFor<br/><small>internal/services/services.go:81</small>"]
  end
  subgraph g12["internal/investigate/digest.go"]
    n44["Bundle.Digest<br/><small>internal/investigate/digest.go:16</small>"]
  end
  subgraph g13["internal/investigate/investigate.go"]
    n45["Investigator.Run<br/><small>internal/investigate/investigate.go:131</small>"]
  end
  subgraph g14["internal/demo/demo.go"]
    n55["Source.GetJSON<br/><small>internal/demo/demo.go:83</small>"]
    n56["Source.Query<br/><small>internal/demo/demo.go:335</small>"]
    n63["Source.QueryRange<br/><small>internal/demo/demo.go:414</small>"]
    n78["Source.Fetch<br/><small>internal/demo/demo.go:470</small>"]
  end
  subgraph g15["internal/vm/vm.go"]
    n58["Client.Query<br/><small>internal/vm/vm.go:31</small>"]
    n64["Client.QueryRange<br/><small>internal/vm/vm.go:82</small>"]
  end
  subgraph g16["internal/authjwt/authjwt.go"]
    n65["Verifier.Verify<br/><small>internal/authjwt/authjwt.go:88</small>"]
  end
  subgraph g17["internal/door/door.go"]
    n69["Name<br/><small>internal/door/door.go:97</small>"]
    n70["NewResolver<br/><small>internal/door/door.go:33</small>"]
    n71["Resolver.Namespace<br/><small>internal/door/door.go:57</small>"]
  end
  subgraph g18["internal/kuma/kuma.go"]
    n79["Client.Fetch<br/><small>internal/kuma/kuma.go:69</small>"]
  end
  n0 --> n1
  n0 -.->|?| n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
  n0 --> n7
  n0 --> n8
  n1 --> n9
  n5 -.->|?| n10
  n5 --> n11
  n5 --> n12
  n5 --> n13
  n5 --> n14
  n5 --> n15
  n5 --> n16
  n5 --> n17
  n5 --> n18
  n5 --> n19
  n5 --> n20
  n6 --> n21
  n6 --> n22
  n6 --> n23
  n11 --> n24
  n13 --> n24
  n14 --> n25
  n14 --> n26
  n14 --> n27
  n14 --> n28
  n14 --> n11
  n14 --> n29
  n14 --> n30
  n14 --> n31
  n14 --> n32
  n14 --> n19
  n14 --> n20
  n15 --> n28
  n15 --> n32
  n16 -.->|?| n33
  n16 --> n2
  n16 --> n34
  n16 --> n35
  n16 --> n36
  n16 --> n32
  n16 --> n37
  n16 --> n38
  n17 --> n39
  n18 --> n10
  n18 --> n13
  n18 --> n40
  n18 -.->|?| n41
  n19 --> n42
  n21 --> n10
  n21 --> n43
  n21 -.->|?| n44
  n21 -.->|?| n45
  n21 --> n2
  n21 --> n46
  n21 --> n47
  n21 --> n32
  n21 --> n48
  n21 --> n49
  n22 --> n35
  n22 --> n32
  n22 --> n50
  n22 --> n51
  n25 --> n52
  n25 --> n53
  n25 --> n54
  n25 -.->|??| n55
  n25 -.->|??| n56
  n25 -.->|??| n57
  n25 -.->|??| n58
  n26 --> n59
  n26 --> n60
  n26 --> n53
  n26 --> n54
  n26 --> n61
  n26 -.->|??| n55
  n26 -.->|??| n57
  n27 --> n60
  n27 --> n62
  n27 --> n53
  n27 --> n54
  n27 -.->|??| n63
  n27 -.->|??| n64
  n29 --> n10
  n29 --> n13
  n31 --> n65
  n31 --> n66
  n33 --> n10
  n33 --> n43
  n37 --> n33
  n37 --> n10
  n37 --> n43
  n37 --> n2
  n39 -.->|??| n63
  n39 --> n67
  n39 --> n68
  n39 -.->|??| n64
  n40 -.->|??| n43
  n40 -.->|??| n55
  n40 -.->|??| n56
  n40 --> n69
  n40 --> n70
  n40 -.->|??| n71
  n40 -.->|??| n57
  n40 --> n72
  n40 --> n73
  n40 --> n74
  n40 --> n75
  n40 --> n76
  n40 --> n77
  n40 -.->|??| n58
  n42 -.->|??| n78
  n42 -.->|??| n55
  n42 -.->|??| n56
  n42 --> n70
  n42 -.->|??| n57
  n42 -.->|??| n79
  n42 -.->|??| n58
  n44 -.->|?| n10
  n45 --> n43
  n45 --> n69
  n45 --> n70
  n46 --> n53
  n47 --> n10
  n47 --> n2
  n47 --> n32
  n47 --> n48
  n47 --> n49
  n47 --> n40
  n48 --> n2
  n48 --> n35
  n48 --> n36
  n48 --> n32
  n49 --> n10
  n50 --> n2
  n59 --> n54
  n59 -.->|?| n13
  n74 --> n76
  t0["+5 more"]:::faint
  n42 -.- t0
  t1["+4 more"]:::faint
  n44 -.- t1
  t2["+12 more"]:::faint
  n45 -.- t2
  t3["+2 more"]:::faint
  n46 -.- t3
  t4["+3 more"]:::faint
  n47 -.- t4
  t5["+2 more"]:::faint
  n48 -.- t5
  t6["+2 more"]:::faint
  n50 -.- t6
  t7["+2 more"]:::faint
  n54 -.- t7
  t8["+1 more"]:::faint
  n55 -.- t8
  t9["+4 more"]:::faint
  n56 -.- t9
  t10["+1 more"]:::faint
  n57 -.- t10
  t11["+1 more"]:::faint
  n59 -.- t11
  t12["+3 more"]:::faint
  n63 -.- t12
  t13["+4 more"]:::faint
  n65 -.- t13
  t14["+1 more"]:::faint
  n71 -.- t14
  t15["+1 more"]:::faint
  n77 -.- t15
  t16["+1 more"]:::faint
  n78 -.- t16
  t17["+6 more"]:::faint
  n79 -.- t17
  classDef faint fill:#eee,stroke:#bbb,color:#777
```
