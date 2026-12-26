---
title: 概要
---

- $t_M(n)$ は最悪のケースです。レジスタ プログラムには単位コストと対数コスト (@def:pnp-time) があります。
- Pは機種に依存しませんが、$\mathrm{mul}$の単価は多項式(@thm:pnp-multitape、@thm:pnp-register-cost、@prop:pnp-unit-cost)ではありません。
- 有界停止は単項の P で行われ、二進では行われません。プレスバーガー演算には 2 倍の指数関数時間が必要です (@prop:pnp-bounded-halting-decidable、@thm:pnp-fischer-rabin)。
- NP は、多項式で有界された $\Sigma_1$ セット (@prop:pnp-np-sigma-one) のクラスです。
- $T$ ステップの実行は、$O(T^2)$ 節を含む CNF 式であり、クックとレビンの定理 (@thm:pnp-bounded-tableau) を証明します。
- 対角化により相対化され、オラクルは NP (@thm:pnp-baker-gill-solovay) に対して P の両側に存在します。

|記号 |意味 |セクション |
| --- | --- | --- |
| $t_M(n)$ |長さ $n$ の入力に対する $M$ のほとんどのステップ | |
| $\ell(x)$ | $x$ の 2 進数の桁数 | |
| $\mathrm{TIME}(t)$ |時間内に決定されたセットは 1 つのテープで $O(t(n))$ | |
| $\mathrm{BH}$、$\mathrm{BH}_2$ |有界停止、単項およびバイナリの境界 | |
| $z_{t, x, \sigma}$ |セル $x$ は、$t$ ステップ後に $\sigma$ を保持します。 |
| $\mathrm{P}^A$、$\mathrm{NP}^A$ | $\mathrm{P}$ および $\mathrm{NP}$ とオラクル $A$ | @sec:pnp-relativize |
