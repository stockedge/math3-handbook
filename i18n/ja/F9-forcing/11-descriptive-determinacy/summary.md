---
title: 概要
---

- Borel セットには $\omega_1$ レベル (@def:dsdt-borel) があります。射影と補数により射影集合 (@def:dsdt-projective) が得られます。一部の分析セットは Borel (@thm:dsdt-analytic-not-borel) ではありません。
- 分析セットはツリー (@lem:dsdt-tree-form) によって与えられ、共分析セットはツリーが十分に根拠があるかどうかを尋ねます。セットは、それが分析的かつ共分析的である場合にのみ Borel です (@thm:dsdt-suslin)。
- 数えられない各分析セットには完全なサブセット (@thm:dsdt-perfect-set) があります。各分析セットは測定可能であり、Baire (@thm:dsdt-baire-property) のプロパティを持ちます。
- $\boldsymbol{\Sigma}^1_2$ ステートメントは、$\mathbf{L}$ と $\mathbf{V}$ の間、および $M$ と $M[G]$ (@thm:dsdt-shoenfield) の間で絶対的です。したがって、算数の問題（@cor:dsdt-arithmetic）を強制法的に決定することはできません。
- $\mathbf{L}$ では、実数は $\Delta^1_2$ の順序 (@thm:dsdt-l-wellorder) を持ち、一部の $\Delta^1_2$ セットは測定可能ではありません (@prop:dsdt-l-bad-set)。
- オープンゲームとクローズドゲームが決定されます(@thm:dsdt-gale-stewart)。選択の公理によれば、一部のゲームはそうではありません (@prop:dsdt-undetermined)。
- セットに適したゲームが決定された場合、そのセットは通常 (@thm:dsdt-perfect-set-game、@thm:dsdt-banach-mazur) になります。したがって、$\mathsf{AD}$ は実数のすべての集合を正則にし、選択公理 (@thm:dsdt-ad) を否定します。
- 測定可能な基数は、分析ゲームが決定されることを意味します (@thm:dsdt-analytic-determinacy)。ウッディン カージナルスは、$\mathbf{L}(\mathbb{R})$ (@fig:dsdt-map) のすべてのゲームまで、さらに多くの特典を提供します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathcal{N}$、$\mathcal{C}$ |スペース $\omega^\omega$ および $2^\omega$ | |
| $[s]$ |有限シーケンス $s$ で始まる $x$ のセット | |
| $\boldsymbol{\Sigma}^0_\alpha$、$\boldsymbol{\Pi}^0_\alpha$、$\boldsymbol{\Delta}^0_\alpha$ | Borel 階層のレベル | |
| $\boldsymbol{\Sigma}^1_n$、$\boldsymbol{\Pi}^1_n$、$\boldsymbol{\Delta}^1_n$ |射影クラス | |
| $\Sigma^1_n(a)$、$\Pi^1_n(a)$ |パラメータ $a$ を持つ Lightface クラス | |
| $(a)_i$ | $a$ がコード化するシーケンス内の実数 $i$ | |
| $[T]$、$T_x$ | $T$ のブランチのセット。点 $x$ 上の木 | |
| $<_{\mathrm{KB}}$ |クLean・ブラウワー秩序 | @sec:dsdt-trees |
| $\mathrm{WO}$ | $\omega$ の順序のコードのセット | |
| $\mu$ | $\mathcal{C}$のコインメジャー | |
| $G(A)$、$G_X(A)$ | $\omega$ または $X$ の動きで、$A$ で私が勝つゲーム | @sec:dsdt-games |
| $\mathsf{AD}$ |決定性の公理 | @sec:dsdt-determinacy |
