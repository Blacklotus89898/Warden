# Call tree

Edges: solid = resolved, `?` = guessed by name, `??` = ambiguous, grey = unresolved or library.

| Entry point | Functions | Cut off |
|---|---:|---:|
| [`cmd/warden-demo/main.go::main`](#cmdwarden-demomaingomain) | 80 | 75 |
| [`cmd/warden-fixcheck/main.go::main`](#cmdwarden-fixcheckmaingomain) | 19 | 0 |
| [`main.go::main`](#maingomain) | 80 | 96 |

## `cmd/warden-demo/main.go::main`

80 functions, 156 calls, 75 cut off by limits

```mermaid
flowchart LR
  subgraph g0["cmd/warden-demo/main.go"]
    n0["main<br/><small>cmd/warden-demo/main.go:41</small>"]
    n1["fail<br/><small>cmd/warden-demo/main.go:155</small>"]
    n2["seed<br/><small>cmd/warden-demo/main.go:100</small>"]
  end
  subgraph g1["internal/demo/demo.go"]
    n3["Credentials<br/><small>internal/demo/demo.go:572</small>"]
    n4["New<br/><small>internal/demo/demo.go:69</small>"]
    n69["Source.GetJSON<br/><small>internal/demo/demo.go:86</small>"]
    n70["Source.Query<br/><small>internal/demo/demo.go:382</small>"]
    n77["Source.QueryRange<br/><small>internal/demo/demo.go:467</small>"]
  end
  subgraph g2["internal/demo/kb.go"]
    n5["WriteKB<br/><small>internal/demo/kb.go:18</small>"]
  end
  subgraph g3["internal/journal/journal.go"]
    n6["Open<br/><small>internal/journal/journal.go:72</small>"]
    n10["Journal.ByRef<br/><small>internal/journal/journal.go:133</small>"]
    n11["Journal.Counts<br/><small>internal/journal/journal.go:146</small>"]
    n12["Journal.List<br/><small>internal/journal/journal.go:118</small>"]
    n27["Journal.query<br/><small>internal/journal/journal.go:166</small>"]
    n41["Journal.Append<br/><small>internal/journal/journal.go:91</small>"]
    n42["Journal.Claim<br/><small>internal/journal/journal.go:109</small>"]
    n43["Journal.CountSince<br/><small>internal/journal/journal.go:138</small>"]
  end
  subgraph g4["internal/server/server.go"]
    n7["Server.Routes<br/><small>internal/server/server.go:409</small>"]
    n8["Server.Start<br/><small>internal/server/server.go:165</small>"]
    n15["Server.Accept<br/><small>internal/server/server.go:224</small>"]
    n16["Server.historyJSON<br/><small>internal/server/server.go:628</small>"]
    n17["Server.mapJSON<br/><small>internal/server/server.go:566</small>"]
    n18["Server.servicesJSON<br/><small>internal/server/server.go:601</small>"]
    n19["writeJSON<br/><small>internal/server/server.go:655</small>"]
    n24["Server.investigate<br/><small>internal/server/server.go:259</small>"]
    n38["Server.now<br/><small>internal/server/server.go:210</small>"]
    n44["Server.cap<br/><small>internal/server/server.go:203</small>"]
    n45["Server.skip<br/><small>internal/server/server.go:217</small>"]
    n46["newID<br/><small>internal/server/server.go:197</small>"]
    n60["Server.digestActions<br/><small>internal/server/server.go:391</small>"]
    n61["Server.hold<br/><small>internal/server/server.go:295</small>"]
    n62["Server.send<br/><small>internal/server/server.go:355</small>"]
    n63["groupKey<br/><small>internal/server/server.go:286</small>"]
  end
  subgraph g5["internal/alert/alert.go"]
    n9["Alert.Name<br/><small>internal/alert/alert.go:44</small>"]
    n39["Alert.Key<br/><small>internal/alert/alert.go:35</small>"]
    n56["Alert.Namespace<br/><small>internal/alert/alert.go:47</small>"]
  end
  subgraph g6["internal/server/console.go"]
    n13["Server.consoleRoutes<br/><small>internal/server/console.go:46</small>"]
    n14["Server.credMetrics<br/><small>internal/server/console.go:431</small>"]
    n32["Server.handleDiagnosis<br/><small>internal/server/console.go:384</small>"]
    n33["Server.handleInvestigate<br/><small>internal/server/console.go:315</small>"]
    n34["Server.investigationRows<br/><small>internal/server/console.go:277</small>"]
    n35["Server.signInRequired<br/><small>internal/server/console.go:233</small>"]
    n36["Server.user<br/><small>internal/server/console.go:208</small>"]
    n37["Server.withFixOutcomes<br/><small>internal/server/console.go:452</small>"]
  end
  subgraph g7["internal/server/token.go"]
    n20["Server.alertRejected<br/><small>internal/server/token.go:52</small>"]
    n21["Server.needToken<br/><small>internal/server/token.go:36</small>"]
    n22["Server.tokenMetrics<br/><small>internal/server/token.go:58</small>"]
    n51["Server.tokenOK<br/><small>internal/server/token.go:15</small>"]
  end
  subgraph g8["internal/fixer/fixer.go"]
    n23["Fixer.Poll<br/><small>internal/fixer/fixer.go:440</small>"]
    n53["Fixer.load<br/><small>internal/fixer/fixer.go:143</small>"]
    n54["Fixer.now<br/><small>internal/fixer/fixer.go:118</small>"]
    n57["Fixer.Handle<br/><small>internal/fixer/fixer.go:179</small>"]
  end
  subgraph g9["internal/server/summary.go"]
    n25["Server.summaryLoop<br/><small>internal/server/summary.go:66</small>"]
    n26["Summary.enabled<br/><small>internal/server/summary.go:32</small>"]
    n64["Server.SendSummary<br/><small>internal/server/summary.go:83</small>"]
    n65["Summary.next<br/><small>internal/server/summary.go:57</small>"]
  end
  subgraph g10["internal/console/console.go"]
    n28["Console.Blast<br/><small>internal/console/console.go:431</small>"]
    n29["Console.Timeline<br/><small>internal/console/console.go:121</small>"]
    n30["Console.Traffic<br/><small>internal/console/console.go:359</small>"]
    n66["BlastQueries<br/><small>internal/console/console.go:418</small>"]
    n67["ValidNamespace<br/><small>internal/console/console.go:83</small>"]
    n68["clean<br/><small>internal/console/console.go:116</small>"]
    n73["Console.journalEntries<br/><small>internal/console/console.go:241</small>"]
    n74["Console.now<br/><small>internal/console/console.go:72</small>"]
    n75["short<br/><small>internal/console/console.go:109</small>"]
    n76["TrafficQueries<br/><small>internal/console/console.go:337</small>"]
  end
  subgraph g11["internal/creds/creds.go"]
    n31["Schedule<br/><small>internal/creds/creds.go:90</small>"]
  end
  subgraph g12["internal/fix/fix.go"]
    n40["Proposal.Key<br/><small>internal/fix/fix.go:48</small>"]
  end
  subgraph g13["internal/services/history.go"]
    n47["Builder.History<br/><small>internal/services/history.go:63</small>"]
  end
  subgraph g14["internal/statusmap/statusmap.go"]
    n48["Builder.Build<br/><small>internal/statusmap/statusmap.go:219</small>"]
    n49["Map.Attach<br/><small>internal/statusmap/statusmap.go:526</small>"]
  end
  subgraph g15["internal/services/services.go"]
    n50["Builder.Build<br/><small>internal/services/services.go:174</small>"]
  end
  subgraph g16["internal/demo/github.go"]
    n52["GitHub.PR<br/><small>internal/demo/github.go:78</small>"]
  end
  subgraph g17["internal/gh/gh.go"]
    n55["Client.PR<br/><small>internal/gh/gh.go:228</small>"]
  end
  subgraph g18["internal/investigate/digest.go"]
    n58["Bundle.Digest<br/><small>internal/investigate/digest.go:17</small>"]
  end
  subgraph g19["internal/investigate/investigate.go"]
    n59["Investigator.Run<br/><small>internal/investigate/investigate.go:145</small>"]
  end
  subgraph g20["internal/kube/kube.go"]
    n71["Client.GetJSON<br/><small>internal/kube/kube.go:130</small>"]
  end
  subgraph g21["internal/vm/vm.go"]
    n72["Client.Query<br/><small>internal/vm/vm.go:31</small>"]
    n78["Client.QueryRange<br/><small>internal/vm/vm.go:82</small>"]
  end
  subgraph g22["internal/redact/redact.go"]
    n79["String<br/><small>internal/redact/redact.go:22</small>"]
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
  n7 -.->|registers| n20
  n7 --> n21
  n7 --> n22
  n8 -.->|?| n23
  n8 --> n24
  n8 --> n25
  n8 --> n26
  n10 --> n27
  n12 --> n27
  n13 --> n28
  n13 --> n29
  n13 --> n30
  n13 --> n31
  n13 --> n10
  n13 -.->|registers| n32
  n13 -.->|registers| n33
  n13 --> n34
  n13 --> n35
  n13 --> n36
  n13 --> n37
  n13 --> n38
  n13 --> n18
  n13 --> n19
  n14 --> n31
  n14 --> n38
  n15 -.->|??| n39
  n15 -.->|??| n40
  n15 --> n41
  n15 --> n42
  n15 --> n43
  n15 --> n44
  n15 --> n38
  n15 --> n45
  n15 --> n46
  n16 --> n47
  n17 --> n9
  n17 --> n12
  n17 --> n48
  n17 -.->|?| n49
  n18 --> n50
  n21 --> n51
  n23 -.->|??| n52
  n23 --> n53
  n23 --> n54
  n23 -.->|??| n55
  n23 -.->|?| n41
  n24 --> n9
  n24 --> n56
  n24 -.->|?| n57
  n24 -.->|?| n58
  n24 -.->|?| n59
  n24 --> n41
  n24 --> n60
  n24 --> n61
  n24 --> n38
  n24 --> n62
  n24 --> n63
  n25 --> n43
  n25 --> n38
  n25 --> n64
  n25 --> n65
  n28 --> n66
  n28 --> n67
  n28 --> n68
  n28 -.->|??| n69
  n28 -.->|??| n70
  n28 -.->|??| n71
  n28 -.->|??| n72
  n29 --> n73
  n29 --> n74
  n29 --> n67
  n29 --> n68
  n29 --> n75
  n29 -.->|??| n69
  n29 -.->|??| n71
  n30 --> n74
  n30 --> n76
  n30 --> n67
  n30 --> n68
  n30 -.->|??| n77
  n30 -.->|??| n78
  n32 --> n41
  n32 --> n10
  n32 --> n79
  n32 --> n19
  n33 -.->|?| n59
  n33 --> n41
  n33 --> n43
  n33 --> n44
  n33 --> n38
  n33 --> n46
  n33 --> n19
  n34 --> n9
  n34 --> n12
  n37 --> n12
  n39 --> n9
  n39 --> n56
  n45 --> n39
  n45 --> n9
  n45 --> n56
  n45 --> n41
  n47 -.->|??| n77
  n47 -.->|??| n78
  n48 -.->|??| n56
  n48 -.->|??| n69
  n48 -.->|??| n70
  n48 -.->|??| n71
  n48 -.->|??| n72
  n50 -.->|??| n69
  n50 -.->|??| n70
  n50 -.->|??| n71
  n50 -.->|??| n72
  n53 --> n54
  n57 --> n54
  n57 -.->|?| n41
  n57 --> n79
  n58 -.->|?| n9
  n58 --> n79
  n59 --> n56
  n59 --> n79
  n60 --> n67
  n61 --> n9
  n61 --> n41
  n61 --> n79
  n61 --> n38
  n61 --> n62
  n61 --> n63
  n61 --> n48
  n62 --> n41
  n62 --> n43
  n62 --> n44
  n62 --> n38
  n63 --> n9
  n64 --> n41
  n68 --> n79
  n73 --> n68
  n73 -.->|?| n12
  t0["+1 more"]:::faint
  n32 -.- t0
  t1["+2 more"]:::faint
  n33 -.- t1
  t2["+2 more"]:::faint
  n36 -.- t2
  t3["+2 more"]:::faint
  n47 -.- t3
  t4["+10 more"]:::faint
  n48 -.- t4
  t5["+9 more"]:::faint
  n50 -.- t5
  t6["+2 more"]:::faint
  n55 -.- t6
  t7["+2 more"]:::faint
  n57 -.- t7
  t8["+5 more"]:::faint
  n58 -.- t8
  t9["+16 more"]:::faint
  n59 -.- t9
  t10["+2 more"]:::faint
  n60 -.- t10
  t11["+2 more"]:::faint
  n61 -.- t11
  t12["+4 more"]:::faint
  n62 -.- t12
  t13["+4 more"]:::faint
  n64 -.- t13
  t14["+1 more"]:::faint
  n68 -.- t14
  t15["+1 more"]:::faint
  n69 -.- t15
  t16["+4 more"]:::faint
  n70 -.- t16
  t17["+1 more"]:::faint
  n71 -.- t17
  t18["+2 more"]:::faint
  n73 -.- t18
  t19["+3 more"]:::faint
  n77 -.- t19
  classDef faint fill:#eee,stroke:#bbb,color:#777
```

## `cmd/warden-fixcheck/main.go::main`

19 functions, 23 calls

```mermaid
flowchart LR
  subgraph g0["cmd/warden-fixcheck/main.go"]
    n0["main<br/><small>cmd/warden-fixcheck/main.go:21</small>"]
    n1["run<br/><small>cmd/warden-fixcheck/main.go:23</small>"]
  end
  subgraph g1["internal/fix/check.go"]
    n2["Check<br/><small>internal/fix/check.go:23</small>"]
    n4["diff<br/><small>internal/fix/check.go:91</small>"]
    n5["imageRepo<br/><small>internal/fix/check.go:163</small>"]
    n6["kindOf<br/><small>internal/fix/check.go:127</small>"]
    n16["containerAt<br/><small>internal/fix/check.go:147</small>"]
  end
  subgraph g2["internal/fix/rules.go"]
    n3["ParseRules<br/><small>internal/fix/rules.go:31</small>"]
    n14["Rule.CeilingMi<br/><small>internal/fix/rules.go:65</small>"]
    n15["Rules.Match<br/><small>internal/fix/rules.go:52</small>"]
  end
  subgraph g3["internal/fix/manifest.go"]
    n7["docNamespace<br/><small>internal/fix/manifest.go:68</small>"]
    n8["documents<br/><small>internal/fix/manifest.go:16</small>"]
    n9["scalar<br/><small>internal/fix/manifest.go:48</small>"]
    n10["splice<br/><small>internal/fix/manifest.go:190</small>"]
    n17["folderNamespace<br/><small>internal/fix/manifest.go:60</small>"]
    n18["get<br/><small>internal/fix/manifest.go:36</small>"]
  end
  subgraph g4["internal/fix/propose_test.go"]
    n11["ceil<br/><small>internal/fix/propose_test.go:14</small>"]
  end
  subgraph g5["internal/fix/quantity.go"]
    n12["FormatMi<br/><small>internal/fix/quantity.go:50</small>"]
    n13["ParseMi<br/><small>internal/fix/quantity.go:22</small>"]
  end
  n0 --> n1
  n1 --> n2
  n1 --> n3
  n2 --> n4
  n2 --> n5
  n2 --> n6
  n2 --> n7
  n2 --> n8
  n2 --> n9
  n2 --> n10
  n2 -.->|registers| n11
  n2 --> n12
  n2 --> n13
  n2 -.->|?| n14
  n2 --> n15
  n3 --> n13
  n4 --> n16
  n4 --> n4
  n7 --> n17
  n7 --> n9
  n9 --> n18
  n14 --> n13
  n16 --> n18
  classDef faint fill:#eee,stroke:#bbb,color:#777
```

## `main.go::main`

80 functions, 137 calls, 96 cut off by limits

```mermaid
flowchart LR
  subgraph g0["main.go"]
    n0["main<br/><small>main.go:44</small>"]
    n14["apiTokenFromEnv<br/><small>main.go:269</small>"]
    n15["authFromEnv<br/><small>main.go:291</small>"]
    n16["envOr<br/><small>main.go:232</small>"]
    n17["fixerFromEnv<br/><small>main.go:242</small>"]
    n18["linkURL<br/><small>main.go:224</small>"]
  end
  subgraph g1["internal/creds/creds.go"]
    n1["Load<br/><small>internal/creds/creds.go:49</small>"]
    n19["Parse<br/><small>internal/creds/creds.go:58</small>"]
    n45["Schedule<br/><small>internal/creds/creds.go:90</small>"]
  end
  subgraph g2["internal/fix/quantity.go"]
    n2["ParseMi<br/><small>internal/fix/quantity.go:22</small>"]
  end
  subgraph g3["internal/journal/journal.go"]
    n3["Journal.Append<br/><small>internal/journal/journal.go:91</small>"]
    n4["Open<br/><small>internal/journal/journal.go:72</small>"]
    n24["Journal.ByRef<br/><small>internal/journal/journal.go:133</small>"]
    n25["Journal.Counts<br/><small>internal/journal/journal.go:146</small>"]
    n26["Journal.List<br/><small>internal/journal/journal.go:118</small>"]
    n41["Journal.query<br/><small>internal/journal/journal.go:166</small>"]
    n55["Journal.Claim<br/><small>internal/journal/journal.go:109</small>"]
    n56["Journal.CountSince<br/><small>internal/journal/journal.go:138</small>"]
  end
  subgraph g4["internal/journal/retention.go"]
    n5["RetentionDays<br/><small>internal/journal/retention.go:66</small>"]
    n6["RunRetention<br/><small>internal/journal/retention.go:80</small>"]
    n20["Journal.Prune<br/><small>internal/journal/retention.go:30</small>"]
  end
  subgraph g5["internal/journal/snapshot.go"]
    n7["SnapshotFile<br/><small>internal/journal/snapshot.go:19</small>"]
    n21["checkCopy<br/><small>internal/journal/snapshot.go:59</small>"]
    n22["readOnlyURI<br/><small>internal/journal/snapshot.go:49</small>"]
  end
  subgraph g6["internal/kube/kube.go"]
    n8["InCluster<br/><small>internal/kube/kube.go:65</small>"]
  end
  subgraph g7["internal/notify/webhook.go"]
    n9["ParseFormat<br/><small>internal/notify/webhook.go:23</small>"]
  end
  subgraph g8["internal/server/server.go"]
    n10["Server.InvestigationURL<br/><small>internal/server/server.go:374</small>"]
    n11["Server.Routes<br/><small>internal/server/server.go:409</small>"]
    n12["Server.Start<br/><small>internal/server/server.go:165</small>"]
    n29["Server.Accept<br/><small>internal/server/server.go:224</small>"]
    n30["Server.historyJSON<br/><small>internal/server/server.go:628</small>"]
    n31["Server.mapJSON<br/><small>internal/server/server.go:566</small>"]
    n32["Server.servicesJSON<br/><small>internal/server/server.go:601</small>"]
    n33["writeJSON<br/><small>internal/server/server.go:655</small>"]
    n38["Server.investigate<br/><small>internal/server/server.go:259</small>"]
    n52["Server.now<br/><small>internal/server/server.go:210</small>"]
    n57["Server.cap<br/><small>internal/server/server.go:203</small>"]
    n58["Server.skip<br/><small>internal/server/server.go:217</small>"]
    n59["newID<br/><small>internal/server/server.go:197</small>"]
    n73["Server.digestActions<br/><small>internal/server/server.go:391</small>"]
    n74["Server.hold<br/><small>internal/server/server.go:295</small>"]
    n75["Server.send<br/><small>internal/server/server.go:355</small>"]
    n76["groupKey<br/><small>internal/server/server.go:286</small>"]
  end
  subgraph g9["internal/server/summary.go"]
    n13["ParseSummaryAt<br/><small>internal/server/summary.go:35</small>"]
    n39["Server.summaryLoop<br/><small>internal/server/summary.go:66</small>"]
    n40["Summary.enabled<br/><small>internal/server/summary.go:32</small>"]
    n77["Server.SendSummary<br/><small>internal/server/summary.go:83</small>"]
    n78["Summary.next<br/><small>internal/server/summary.go:57</small>"]
  end
  subgraph g10["internal/alert/alert.go"]
    n23["Alert.Name<br/><small>internal/alert/alert.go:44</small>"]
    n53["Alert.Key<br/><small>internal/alert/alert.go:35</small>"]
    n69["Alert.Namespace<br/><small>internal/alert/alert.go:47</small>"]
  end
  subgraph g11["internal/server/console.go"]
    n27["Server.consoleRoutes<br/><small>internal/server/console.go:46</small>"]
    n28["Server.credMetrics<br/><small>internal/server/console.go:431</small>"]
    n46["Server.handleDiagnosis<br/><small>internal/server/console.go:384</small>"]
    n47["Server.handleInvestigate<br/><small>internal/server/console.go:315</small>"]
    n48["Server.investigationRows<br/><small>internal/server/console.go:277</small>"]
    n49["Server.signInRequired<br/><small>internal/server/console.go:233</small>"]
    n50["Server.user<br/><small>internal/server/console.go:208</small>"]
    n51["Server.withFixOutcomes<br/><small>internal/server/console.go:452</small>"]
  end
  subgraph g12["internal/server/token.go"]
    n34["Server.alertRejected<br/><small>internal/server/token.go:52</small>"]
    n35["Server.needToken<br/><small>internal/server/token.go:36</small>"]
    n36["Server.tokenMetrics<br/><small>internal/server/token.go:58</small>"]
    n64["Server.tokenOK<br/><small>internal/server/token.go:15</small>"]
  end
  subgraph g13["internal/fixer/fixer.go"]
    n37["Fixer.Poll<br/><small>internal/fixer/fixer.go:440</small>"]
    n66["Fixer.load<br/><small>internal/fixer/fixer.go:143</small>"]
    n67["Fixer.now<br/><small>internal/fixer/fixer.go:118</small>"]
    n70["Fixer.Handle<br/><small>internal/fixer/fixer.go:179</small>"]
  end
  subgraph g14["internal/console/console.go"]
    n42["Console.Blast<br/><small>internal/console/console.go:431</small>"]
    n43["Console.Timeline<br/><small>internal/console/console.go:121</small>"]
    n44["Console.Traffic<br/><small>internal/console/console.go:359</small>"]
    n79["BlastQueries<br/><small>internal/console/console.go:418</small>"]
  end
  subgraph g15["internal/fix/fix.go"]
    n54["Proposal.Key<br/><small>internal/fix/fix.go:48</small>"]
  end
  subgraph g16["internal/services/history.go"]
    n60["Builder.History<br/><small>internal/services/history.go:63</small>"]
  end
  subgraph g17["internal/statusmap/statusmap.go"]
    n61["Builder.Build<br/><small>internal/statusmap/statusmap.go:219</small>"]
    n62["Map.Attach<br/><small>internal/statusmap/statusmap.go:526</small>"]
  end
  subgraph g18["internal/services/services.go"]
    n63["Builder.Build<br/><small>internal/services/services.go:174</small>"]
  end
  subgraph g19["internal/demo/github.go"]
    n65["GitHub.PR<br/><small>internal/demo/github.go:78</small>"]
  end
  subgraph g20["internal/gh/gh.go"]
    n68["Client.PR<br/><small>internal/gh/gh.go:228</small>"]
  end
  subgraph g21["internal/investigate/digest.go"]
    n71["Bundle.Digest<br/><small>internal/investigate/digest.go:17</small>"]
  end
  subgraph g22["internal/investigate/investigate.go"]
    n72["Investigator.Run<br/><small>internal/investigate/investigate.go:145</small>"]
  end
  n0 --> n1
  n0 --> n2
  n0 -.->|?| n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
  n0 --> n7
  n0 --> n8
  n0 --> n9
  n0 -.->|registers| n10
  n0 --> n11
  n0 --> n12
  n0 --> n13
  n0 --> n14
  n0 --> n15
  n0 --> n16
  n0 --> n17
  n0 --> n18
  n1 --> n19
  n6 --> n20
  n7 --> n21
  n7 --> n22
  n11 -.->|?| n23
  n11 --> n24
  n11 --> n25
  n11 --> n26
  n11 --> n27
  n11 --> n28
  n11 --> n29
  n11 --> n30
  n11 --> n31
  n11 --> n32
  n11 --> n33
  n11 -.->|registers| n34
  n11 --> n35
  n11 --> n36
  n12 -.->|?| n37
  n12 --> n38
  n12 --> n39
  n12 --> n40
  n17 --> n16
  n20 --> n3
  n21 --> n22
  n24 --> n41
  n26 --> n41
  n27 --> n42
  n27 --> n43
  n27 --> n44
  n27 --> n45
  n27 --> n24
  n27 -.->|registers| n46
  n27 -.->|registers| n47
  n27 --> n48
  n27 --> n49
  n27 --> n50
  n27 --> n51
  n27 --> n52
  n27 --> n32
  n27 --> n33
  n28 --> n45
  n28 --> n52
  n29 -.->|??| n53
  n29 -.->|??| n54
  n29 --> n3
  n29 --> n55
  n29 --> n56
  n29 --> n57
  n29 --> n52
  n29 --> n58
  n29 --> n59
  n30 --> n60
  n31 --> n23
  n31 --> n26
  n31 --> n61
  n31 -.->|?| n62
  n32 --> n63
  n35 --> n64
  n37 -.->|??| n65
  n37 --> n66
  n37 --> n67
  n37 -.->|??| n68
  n37 -.->|?| n3
  n38 --> n23
  n38 --> n69
  n38 -.->|?| n70
  n38 -.->|?| n71
  n38 -.->|?| n72
  n38 --> n3
  n38 --> n73
  n38 --> n74
  n38 --> n52
  n38 --> n75
  n38 --> n76
  n39 --> n56
  n39 --> n52
  n39 --> n77
  n39 --> n78
  n42 --> n79
  n46 --> n3
  n46 --> n24
  n46 --> n33
  n47 -.->|?| n72
  n47 --> n3
  n47 --> n56
  n47 --> n57
  n47 --> n52
  n47 --> n59
  n47 --> n33
  n48 --> n23
  n48 --> n26
  n51 --> n26
  n53 --> n23
  n53 --> n69
  n58 --> n53
  n58 --> n23
  n58 --> n69
  n58 --> n3
  n61 -.->|??| n69
  n66 --> n67
  n70 --> n67
  n70 -.->|?| n3
  n71 -.->|?| n23
  n72 --> n69
  n73 --> n10
  n74 --> n23
  n74 --> n3
  n74 --> n52
  n74 --> n75
  n74 --> n76
  n74 --> n61
  n75 --> n3
  n75 --> n56
  n75 --> n10
  n75 --> n57
  n75 --> n52
  n76 --> n23
  n77 --> n3
  t0["+6 more"]:::faint
  n42 -.- t0
  t1["+7 more"]:::faint
  n43 -.- t1
  t2["+6 more"]:::faint
  n44 -.- t2
  t3["+2 more"]:::faint
  n46 -.- t3
  t4["+2 more"]:::faint
  n47 -.- t4
  t5["+2 more"]:::faint
  n50 -.- t5
  t6["+4 more"]:::faint
  n60 -.- t6
  t7["+14 more"]:::faint
  n61 -.- t7
  t8["+13 more"]:::faint
  n63 -.- t8
  t9["+2 more"]:::faint
  n68 -.- t9
  t10["+3 more"]:::faint
  n70 -.- t10
  t11["+6 more"]:::faint
  n71 -.- t11
  t12["+17 more"]:::faint
  n72 -.- t12
  t13["+2 more"]:::faint
  n73 -.- t13
  t14["+3 more"]:::faint
  n74 -.- t14
  t15["+3 more"]:::faint
  n75 -.- t15
  t16["+4 more"]:::faint
  n77 -.- t16
  classDef faint fill:#eee,stroke:#bbb,color:#777
```
