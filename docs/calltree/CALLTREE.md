# Call tree

Edges: solid = resolved, `?` = guessed by name, `??` = ambiguous, grey = unresolved or library.

| Entry point | Functions | Cut off |
|---|---:|---:|
| [`cmd/warden-demo/main.go::main`](#cmdwarden-demomaingomain) | 80 | 55 |
| [`main.go::main`](#maingomain) | 80 | 55 |

## `cmd/warden-demo/main.go::main`

80 functions, 152 calls, 55 cut off by limits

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
    n10["Source.Query<br/><small>internal/demo/demo.go:335</small>"]
    n25["Source.blast<br/><small>internal/demo/demo.go:389</small>"]
    n26["Source.value<br/><small>internal/demo/demo.go:267</small>"]
    n27["namespaces<br/><small>internal/demo/demo.go:235</small>"]
    n28["signal<br/><small>internal/demo/demo.go:248</small>"]
    n59["appsIn<br/><small>internal/demo/demo.go:225</small>"]
    n63["Source.GetJSON<br/><small>internal/demo/demo.go:83</small>"]
    n69["Source.QueryRange<br/><small>internal/demo/demo.go:414</small>"]
    n72["Source.Get<br/><small>internal/demo/demo.go:96</small>"]
    n77["Source.Fetch<br/><small>internal/demo/demo.go:470</small>"]
  end
  subgraph g2["internal/demo/kb.go"]
    n5["WriteKB<br/><small>internal/demo/kb.go:18</small>"]
  end
  subgraph g3["internal/journal/journal.go"]
    n6["Open<br/><small>internal/journal/journal.go:55</small>"]
    n11["Journal.ByRef<br/><small>internal/journal/journal.go:116</small>"]
    n12["Journal.Counts<br/><small>internal/journal/journal.go:129</small>"]
    n13["Journal.List<br/><small>internal/journal/journal.go:101</small>"]
    n29["Journal.query<br/><small>internal/journal/journal.go:147</small>"]
    n39["Journal.Append<br/><small>internal/journal/journal.go:74</small>"]
    n40["Journal.Claim<br/><small>internal/journal/journal.go:92</small>"]
    n41["Journal.CountSince<br/><small>internal/journal/journal.go:121</small>"]
  end
  subgraph g4["internal/server/server.go"]
    n7["Server.Routes<br/><small>internal/server/server.go:369</small>"]
    n8["Server.Start<br/><small>internal/server/server.go:142</small>"]
    n16["Server.Accept<br/><small>internal/server/server.go:187</small>"]
    n17["Server.historyJSON<br/><small>internal/server/server.go:587</small>"]
    n18["Server.mapJSON<br/><small>internal/server/server.go:525</small>"]
    n19["Server.servicesJSON<br/><small>internal/server/server.go:560</small>"]
    n20["writeJSON<br/><small>internal/server/server.go:614</small>"]
    n22["Server.investigate<br/><small>internal/server/server.go:222</small>"]
    n37["Server.now<br/><small>internal/server/server.go:173</small>"]
    n42["Server.cap<br/><small>internal/server/server.go:166</small>"]
    n43["Server.skip<br/><small>internal/server/server.go:180</small>"]
    n44["newID<br/><small>internal/server/server.go:160</small>"]
    n53["Server.digestActions<br/><small>internal/server/server.go:351</small>"]
    n54["Server.hold<br/><small>internal/server/server.go:255</small>"]
    n55["Server.send<br/><small>internal/server/server.go:315</small>"]
    n56["groupKey<br/><small>internal/server/server.go:246</small>"]
  end
  subgraph g5["internal/alert/alert.go"]
    n9["Alert.Name<br/><small>internal/alert/alert.go:44</small>"]
    n38["Alert.Key<br/><small>internal/alert/alert.go:35</small>"]
    n49["Alert.Namespace<br/><small>internal/alert/alert.go:47</small>"]
  end
  subgraph g6["internal/server/console.go"]
    n14["Server.consoleRoutes<br/><small>internal/server/console.go:44</small>"]
    n15["Server.credMetrics<br/><small>internal/server/console.go:424</small>"]
    n34["Server.investigationRows<br/><small>internal/server/console.go:270</small>"]
    n35["Server.signInRequired<br/><small>internal/server/console.go:228</small>"]
    n36["Server.user<br/><small>internal/server/console.go:206</small>"]
    n74["trimUser<br/><small>internal/server/console.go:230</small>"]
  end
  subgraph g7["internal/vm/vm.go"]
    n21["Client.Query<br/><small>internal/vm/vm.go:31</small>"]
    n70["Client.QueryRange<br/><small>internal/vm/vm.go:82</small>"]
  end
  subgraph g8["internal/server/summary.go"]
    n23["Server.summaryLoop<br/><small>internal/server/summary.go:66</small>"]
    n24["Summary.enabled<br/><small>internal/server/summary.go:32</small>"]
    n57["Server.SendSummary<br/><small>internal/server/summary.go:83</small>"]
    n58["Summary.next<br/><small>internal/server/summary.go:57</small>"]
  end
  subgraph g9["internal/console/console.go"]
    n30["Console.Blast<br/><small>internal/console/console.go:423</small>"]
    n31["Console.Timeline<br/><small>internal/console/console.go:117</small>"]
    n32["Console.Traffic<br/><small>internal/console/console.go:351</small>"]
    n60["BlastQueries<br/><small>internal/console/console.go:410</small>"]
    n61["ValidNamespace<br/><small>internal/console/console.go:79</small>"]
    n62["clean<br/><small>internal/console/console.go:112</small>"]
    n65["Console.journalEntries<br/><small>internal/console/console.go:235</small>"]
    n66["Console.now<br/><small>internal/console/console.go:68</small>"]
    n67["short<br/><small>internal/console/console.go:105</small>"]
    n68["TrafficQueries<br/><small>internal/console/console.go:329</small>"]
  end
  subgraph g10["internal/creds/creds.go"]
    n33["Schedule<br/><small>internal/creds/creds.go:90</small>"]
  end
  subgraph g11["internal/services/history.go"]
    n45["Builder.History<br/><small>internal/services/history.go:63</small>"]
    n75["trend<br/><small>internal/services/history.go:114</small>"]
  end
  subgraph g12["internal/services/services.go"]
    n46["Builder.Build<br/><small>internal/services/services.go:160</small>"]
    n76["QueriesFor<br/><small>internal/services/services.go:81</small>"]
  end
  subgraph g13["internal/statusmap/statusmap.go"]
    n47["Builder.Build<br/><small>internal/statusmap/statusmap.go:177</small>"]
    n48["Map.Attach<br/><small>internal/statusmap/statusmap.go:483</small>"]
  end
  subgraph g14["internal/door/door.go"]
    n50["Resolver.Namespace<br/><small>internal/door/door.go:57</small>"]
    n78["NewResolver<br/><small>internal/door/door.go:33</small>"]
  end
  subgraph g15["internal/investigate/digest.go"]
    n51["Bundle.Digest<br/><small>internal/investigate/digest.go:16</small>"]
  end
  subgraph g16["internal/investigate/investigate.go"]
    n52["Investigator.Run<br/><small>internal/investigate/investigate.go:131</small>"]
  end
  subgraph g17["internal/kube/kube.go"]
    n64["Client.GetJSON<br/><small>internal/kube/kube.go:120</small>"]
    n73["Client.Get<br/><small>internal/kube/kube.go:85</small>"]
  end
  subgraph g18["internal/authjwt/authjwt.go"]
    n71["Verifier.Verify<br/><small>internal/authjwt/authjwt.go:88</small>"]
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
  n0 -.->|?| n7
  n0 -.->|?| n8
  n7 -.->|?| n9
  n7 -.->|??| n10
  n7 -.->|?| n11
  n7 -.->|?| n12
  n7 -.->|?| n13
  n7 --> n14
  n7 --> n15
  n7 --> n16
  n7 --> n17
  n7 --> n18
  n7 --> n19
  n7 --> n20
  n7 -.->|??| n21
  n8 --> n22
  n8 --> n23
  n8 -.->|?| n24
  n10 --> n25
  n10 --> n26
  n10 --> n27
  n10 --> n28
  n11 --> n29
  n13 --> n29
  n14 -.->|?| n30
  n14 -.->|?| n31
  n14 -.->|?| n32
  n14 --> n33
  n14 -.->|??| n10
  n14 -.->|?| n11
  n14 --> n34
  n14 --> n35
  n14 --> n36
  n14 --> n37
  n14 --> n19
  n14 --> n20
  n14 -.->|??| n21
  n15 --> n33
  n15 --> n37
  n16 -.->|?| n38
  n16 -.->|?| n39
  n16 -.->|?| n40
  n16 -.->|?| n41
  n16 --> n42
  n16 --> n37
  n16 --> n43
  n16 --> n44
  n17 -.->|?| n45
  n18 -.->|?| n9
  n18 -.->|?| n13
  n18 -.->|??| n46
  n18 -.->|??| n47
  n18 -.->|?| n48
  n19 -.->|??| n46
  n19 -.->|??| n47
  n22 -.->|?| n9
  n22 -.->|??| n49
  n22 -.->|??| n50
  n22 -.->|?| n51
  n22 -.->|?| n52
  n22 -.->|?| n39
  n22 --> n53
  n22 --> n54
  n22 --> n37
  n22 --> n55
  n22 --> n56
  n23 -.->|?| n41
  n23 --> n37
  n23 --> n57
  n23 -.->|?| n58
  n26 --> n59
  n30 --> n60
  n30 --> n61
  n30 --> n62
  n30 -.->|??| n63
  n30 -.->|??| n10
  n30 -.->|??| n64
  n30 -.->|??| n21
  n31 --> n65
  n31 --> n66
  n31 --> n61
  n31 --> n62
  n31 --> n67
  n31 -.->|??| n63
  n31 -.->|??| n64
  n32 --> n66
  n32 --> n68
  n32 --> n61
  n32 --> n62
  n32 -.->|??| n69
  n32 -.->|??| n70
  n34 -.->|?| n9
  n34 -.->|?| n13
  n36 -.->|?| n71
  n36 -.->|??| n72
  n36 -.->|??| n73
  n36 --> n74
  n38 --> n9
  n38 --> n49
  n43 -.->|?| n38
  n43 -.->|?| n9
  n43 -.->|??| n49
  n43 -.->|??| n50
  n43 -.->|?| n39
  n45 -.->|??| n69
  n45 --> n75
  n45 --> n76
  n45 -.->|??| n70
  n46 -.->|??| n77
  n46 -.->|??| n63
  n46 -.->|??| n10
  n46 --> n78
  n46 -.->|??| n64
  n46 -.->|??| n79
  n46 -.->|??| n21
  n47 -.->|??| n49
  n47 -.->|??| n63
  n47 -.->|??| n10
  n47 --> n78
  n47 -.->|??| n50
  n47 -.->|??| n64
  n47 -.->|??| n21
  n51 -.->|?| n9
  n52 -.->|??| n49
  n52 --> n78
  n52 -.->|??| n50
  n53 --> n61
  n54 -.->|?| n9
  n54 -.->|?| n39
  n54 --> n37
  n54 --> n55
  n54 --> n56
  n54 -.->|??| n46
  n54 -.->|??| n47
  n55 -.->|?| n39
  n55 -.->|?| n41
  n55 --> n42
  n55 --> n37
  n56 -.->|?| n9
  n57 -.->|?| n39
  n64 --> n73
  n65 --> n62
  n65 -.->|?| n13
  n69 --> n26
  n69 --> n27
  n69 --> n28
  t0["+5 more"]:::faint
  n46 -.- t0
  t1["+7 more"]:::faint
  n47 -.- t1
  t2["+1 more"]:::faint
  n50 -.- t2
  t3["+4 more"]:::faint
  n51 -.- t3
  t4["+13 more"]:::faint
  n52 -.- t4
  t5["+2 more"]:::faint
  n53 -.- t5
  t6["+3 more"]:::faint
  n54 -.- t6
  t7["+2 more"]:::faint
  n55 -.- t7
  t8["+2 more"]:::faint
  n57 -.- t8
  t9["+2 more"]:::faint
  n62 -.- t9
  t10["+1 more"]:::faint
  n63 -.- t10
  t11["+1 more"]:::faint
  n65 -.- t11
  t12["+4 more"]:::faint
  n71 -.- t12
  t13["+1 more"]:::faint
  n73 -.- t13
  t14["+1 more"]:::faint
  n77 -.- t14
  t15["+6 more"]:::faint
  n79 -.- t15
  classDef faint fill:#eee,stroke:#bbb,color:#777
```

## `main.go::main`

80 functions, 153 calls, 55 cut off by limits

```mermaid
flowchart LR
  subgraph g0["main.go"]
    n0["main<br/><small>main.go:40</small>"]
    n8["envOr<br/><small>main.go:163</small>"]
  end
  subgraph g1["internal/creds/creds.go"]
    n1["Load<br/><small>internal/creds/creds.go:49</small>"]
    n9["Parse<br/><small>internal/creds/creds.go:58</small>"]
    n34["Schedule<br/><small>internal/creds/creds.go:90</small>"]
  end
  subgraph g2["internal/journal/journal.go"]
    n2["Journal.Append<br/><small>internal/journal/journal.go:74</small>"]
    n3["Open<br/><small>internal/journal/journal.go:55</small>"]
    n12["Journal.ByRef<br/><small>internal/journal/journal.go:116</small>"]
    n13["Journal.Counts<br/><small>internal/journal/journal.go:129</small>"]
    n14["Journal.List<br/><small>internal/journal/journal.go:101</small>"]
    n30["Journal.query<br/><small>internal/journal/journal.go:147</small>"]
    n40["Journal.Claim<br/><small>internal/journal/journal.go:92</small>"]
    n41["Journal.CountSince<br/><small>internal/journal/journal.go:121</small>"]
  end
  subgraph g3["internal/kube/kube.go"]
    n4["InCluster<br/><small>internal/kube/kube.go:58</small>"]
    n64["Client.GetJSON<br/><small>internal/kube/kube.go:120</small>"]
    n73["Client.Get<br/><small>internal/kube/kube.go:85</small>"]
  end
  subgraph g4["internal/server/server.go"]
    n5["Server.Routes<br/><small>internal/server/server.go:369</small>"]
    n6["Server.Start<br/><small>internal/server/server.go:142</small>"]
    n17["Server.Accept<br/><small>internal/server/server.go:187</small>"]
    n18["Server.historyJSON<br/><small>internal/server/server.go:587</small>"]
    n19["Server.mapJSON<br/><small>internal/server/server.go:525</small>"]
    n20["Server.servicesJSON<br/><small>internal/server/server.go:560</small>"]
    n21["writeJSON<br/><small>internal/server/server.go:614</small>"]
    n23["Server.investigate<br/><small>internal/server/server.go:222</small>"]
    n38["Server.now<br/><small>internal/server/server.go:173</small>"]
    n42["Server.cap<br/><small>internal/server/server.go:166</small>"]
    n43["Server.skip<br/><small>internal/server/server.go:180</small>"]
    n44["newID<br/><small>internal/server/server.go:160</small>"]
    n53["Server.digestActions<br/><small>internal/server/server.go:351</small>"]
    n54["Server.hold<br/><small>internal/server/server.go:255</small>"]
    n55["Server.send<br/><small>internal/server/server.go:315</small>"]
    n56["groupKey<br/><small>internal/server/server.go:246</small>"]
  end
  subgraph g5["internal/server/summary.go"]
    n7["ParseSummaryAt<br/><small>internal/server/summary.go:35</small>"]
    n24["Server.summaryLoop<br/><small>internal/server/summary.go:66</small>"]
    n25["Summary.enabled<br/><small>internal/server/summary.go:32</small>"]
    n57["Server.SendSummary<br/><small>internal/server/summary.go:83</small>"]
    n58["Summary.next<br/><small>internal/server/summary.go:57</small>"]
  end
  subgraph g6["internal/alert/alert.go"]
    n10["Alert.Name<br/><small>internal/alert/alert.go:44</small>"]
    n39["Alert.Key<br/><small>internal/alert/alert.go:35</small>"]
    n49["Alert.Namespace<br/><small>internal/alert/alert.go:47</small>"]
  end
  subgraph g7["internal/demo/demo.go"]
    n11["Source.Query<br/><small>internal/demo/demo.go:335</small>"]
    n26["Source.blast<br/><small>internal/demo/demo.go:389</small>"]
    n27["Source.value<br/><small>internal/demo/demo.go:267</small>"]
    n28["namespaces<br/><small>internal/demo/demo.go:235</small>"]
    n29["signal<br/><small>internal/demo/demo.go:248</small>"]
    n59["appsIn<br/><small>internal/demo/demo.go:225</small>"]
    n63["Source.GetJSON<br/><small>internal/demo/demo.go:83</small>"]
    n69["Source.QueryRange<br/><small>internal/demo/demo.go:414</small>"]
    n72["Source.Get<br/><small>internal/demo/demo.go:96</small>"]
    n77["Source.Fetch<br/><small>internal/demo/demo.go:470</small>"]
  end
  subgraph g8["internal/server/console.go"]
    n15["Server.consoleRoutes<br/><small>internal/server/console.go:44</small>"]
    n16["Server.credMetrics<br/><small>internal/server/console.go:424</small>"]
    n35["Server.investigationRows<br/><small>internal/server/console.go:270</small>"]
    n36["Server.signInRequired<br/><small>internal/server/console.go:228</small>"]
    n37["Server.user<br/><small>internal/server/console.go:206</small>"]
    n74["trimUser<br/><small>internal/server/console.go:230</small>"]
  end
  subgraph g9["internal/vm/vm.go"]
    n22["Client.Query<br/><small>internal/vm/vm.go:31</small>"]
    n70["Client.QueryRange<br/><small>internal/vm/vm.go:82</small>"]
  end
  subgraph g10["internal/console/console.go"]
    n31["Console.Blast<br/><small>internal/console/console.go:423</small>"]
    n32["Console.Timeline<br/><small>internal/console/console.go:117</small>"]
    n33["Console.Traffic<br/><small>internal/console/console.go:351</small>"]
    n60["BlastQueries<br/><small>internal/console/console.go:410</small>"]
    n61["ValidNamespace<br/><small>internal/console/console.go:79</small>"]
    n62["clean<br/><small>internal/console/console.go:112</small>"]
    n65["Console.journalEntries<br/><small>internal/console/console.go:235</small>"]
    n66["Console.now<br/><small>internal/console/console.go:68</small>"]
    n67["short<br/><small>internal/console/console.go:105</small>"]
    n68["TrafficQueries<br/><small>internal/console/console.go:329</small>"]
  end
  subgraph g11["internal/services/history.go"]
    n45["Builder.History<br/><small>internal/services/history.go:63</small>"]
    n75["trend<br/><small>internal/services/history.go:114</small>"]
  end
  subgraph g12["internal/services/services.go"]
    n46["Builder.Build<br/><small>internal/services/services.go:160</small>"]
    n76["QueriesFor<br/><small>internal/services/services.go:81</small>"]
  end
  subgraph g13["internal/statusmap/statusmap.go"]
    n47["Builder.Build<br/><small>internal/statusmap/statusmap.go:177</small>"]
    n48["Map.Attach<br/><small>internal/statusmap/statusmap.go:483</small>"]
  end
  subgraph g14["internal/door/door.go"]
    n50["Resolver.Namespace<br/><small>internal/door/door.go:57</small>"]
    n78["NewResolver<br/><small>internal/door/door.go:33</small>"]
  end
  subgraph g15["internal/investigate/digest.go"]
    n51["Bundle.Digest<br/><small>internal/investigate/digest.go:16</small>"]
  end
  subgraph g16["internal/investigate/investigate.go"]
    n52["Investigator.Run<br/><small>internal/investigate/investigate.go:131</small>"]
  end
  subgraph g17["internal/authjwt/authjwt.go"]
    n71["Verifier.Verify<br/><small>internal/authjwt/authjwt.go:88</small>"]
  end
  subgraph g18["internal/kuma/kuma.go"]
    n79["Client.Fetch<br/><small>internal/kuma/kuma.go:69</small>"]
  end
  n0 --> n1
  n0 -.->|?| n2
  n0 --> n3
  n0 --> n4
  n0 -.->|?| n5
  n0 -.->|?| n6
  n0 --> n7
  n0 --> n8
  n1 --> n9
  n5 -.->|?| n10
  n5 -.->|??| n11
  n5 -.->|?| n12
  n5 -.->|?| n13
  n5 -.->|?| n14
  n5 --> n15
  n5 --> n16
  n5 --> n17
  n5 --> n18
  n5 --> n19
  n5 --> n20
  n5 --> n21
  n5 -.->|??| n22
  n6 --> n23
  n6 --> n24
  n6 -.->|?| n25
  n11 --> n26
  n11 --> n27
  n11 --> n28
  n11 --> n29
  n12 --> n30
  n14 --> n30
  n15 -.->|?| n31
  n15 -.->|?| n32
  n15 -.->|?| n33
  n15 --> n34
  n15 -.->|??| n11
  n15 -.->|?| n12
  n15 --> n35
  n15 --> n36
  n15 --> n37
  n15 --> n38
  n15 --> n20
  n15 --> n21
  n15 -.->|??| n22
  n16 --> n34
  n16 --> n38
  n17 -.->|?| n39
  n17 -.->|?| n2
  n17 -.->|?| n40
  n17 -.->|?| n41
  n17 --> n42
  n17 --> n38
  n17 --> n43
  n17 --> n44
  n18 -.->|?| n45
  n19 -.->|?| n10
  n19 -.->|?| n14
  n19 -.->|??| n46
  n19 -.->|??| n47
  n19 -.->|?| n48
  n20 -.->|??| n46
  n20 -.->|??| n47
  n23 -.->|?| n10
  n23 -.->|??| n49
  n23 -.->|??| n50
  n23 -.->|?| n51
  n23 -.->|?| n52
  n23 -.->|?| n2
  n23 --> n53
  n23 --> n54
  n23 --> n38
  n23 --> n55
  n23 --> n56
  n24 -.->|?| n41
  n24 --> n38
  n24 --> n57
  n24 -.->|?| n58
  n27 --> n59
  n31 --> n60
  n31 --> n61
  n31 --> n62
  n31 -.->|??| n63
  n31 -.->|??| n11
  n31 -.->|??| n64
  n31 -.->|??| n22
  n32 --> n65
  n32 --> n66
  n32 --> n61
  n32 --> n62
  n32 --> n67
  n32 -.->|??| n63
  n32 -.->|??| n64
  n33 --> n66
  n33 --> n68
  n33 --> n61
  n33 --> n62
  n33 -.->|??| n69
  n33 -.->|??| n70
  n35 -.->|?| n10
  n35 -.->|?| n14
  n37 -.->|?| n71
  n37 -.->|??| n72
  n37 -.->|??| n73
  n37 --> n74
  n39 --> n10
  n39 --> n49
  n43 -.->|?| n39
  n43 -.->|?| n10
  n43 -.->|??| n49
  n43 -.->|??| n50
  n43 -.->|?| n2
  n45 -.->|??| n69
  n45 --> n75
  n45 --> n76
  n45 -.->|??| n70
  n46 -.->|??| n77
  n46 -.->|??| n63
  n46 -.->|??| n11
  n46 --> n78
  n46 -.->|??| n64
  n46 -.->|??| n79
  n46 -.->|??| n22
  n47 -.->|??| n49
  n47 -.->|??| n63
  n47 -.->|??| n11
  n47 --> n78
  n47 -.->|??| n50
  n47 -.->|??| n64
  n47 -.->|??| n22
  n51 -.->|?| n10
  n52 -.->|??| n49
  n52 --> n78
  n52 -.->|??| n50
  n53 --> n61
  n54 -.->|?| n10
  n54 -.->|?| n2
  n54 --> n38
  n54 --> n55
  n54 --> n56
  n54 -.->|??| n46
  n54 -.->|??| n47
  n55 -.->|?| n2
  n55 -.->|?| n41
  n55 --> n42
  n55 --> n38
  n56 -.->|?| n10
  n57 -.->|?| n2
  n64 --> n73
  n65 --> n62
  n65 -.->|?| n14
  n69 --> n27
  n69 --> n28
  n69 --> n29
  t0["+5 more"]:::faint
  n46 -.- t0
  t1["+7 more"]:::faint
  n47 -.- t1
  t2["+1 more"]:::faint
  n50 -.- t2
  t3["+4 more"]:::faint
  n51 -.- t3
  t4["+13 more"]:::faint
  n52 -.- t4
  t5["+2 more"]:::faint
  n53 -.- t5
  t6["+3 more"]:::faint
  n54 -.- t6
  t7["+2 more"]:::faint
  n55 -.- t7
  t8["+2 more"]:::faint
  n57 -.- t8
  t9["+2 more"]:::faint
  n62 -.- t9
  t10["+1 more"]:::faint
  n63 -.- t10
  t11["+1 more"]:::faint
  n65 -.- t11
  t12["+4 more"]:::faint
  n71 -.- t12
  t13["+1 more"]:::faint
  n73 -.- t13
  t14["+1 more"]:::faint
  n77 -.- t14
  t15["+6 more"]:::faint
  n79 -.- t15
  classDef faint fill:#eee,stroke:#bbb,color:#777
```
