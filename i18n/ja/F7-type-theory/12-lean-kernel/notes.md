---
title: 注意事項
---

## 歴史

De Bruijn は、小さなチェッカーがすべての校正を読めるように Automath を設計しました。また、彼の言語に関する説明では、F4 が de Bruijn 基準 [@debruijn1970] と呼ぶという考えを述べています。ディアコネスクは 1975 年に選択公理が成り立つトポスがブール値 [@diaconescu1975] であることを証明し、グッドマンとマイヒルは構成的集合論 [@goodman1978] の議論を与えました。 De Moura、Kong、Avigad、van Doorn、von Raumer は 2015 年に最初のLeanについて説明し、小さなカーネルは開発者 [@demoura2015] から分離されました。 De Moura と Ullrich は、システムの大部分が Lean 自体 [@demoura2021] で書かれた新しい実装である Lean 4 について説明しました。 Carneiro は、Lean 3 の型理論を完全に書き留め、そのモデルを集合論 [@carneiro2019] で構築し、その後、Lean 4 のカーネルを再度 Lean で `lean4lean` [@carneiro2024] として書きました。

## どこへ行くのか

第 13 章では、この章の核となる型理論の強度を測定します。ここでは @thm:lkern-carneiro で述べられている、アクセスできない基数を使用した集合論に対するLeanの一貫性がその主題です。

## その他の書籍

[@leanreference2026] は、証明の検証に関するアドバイスとともに、Leanの公理、エクスポート形式、外部カーネルを提供します。 [@avigad2024tpil] は、ユーザーの側から Lean の公理と商を紹介します。 [@carneiro2019] は、Lean 3 のカーネルの完全なルールと、@thm:lkern-carneiro の事実の証明を提供します。
