---
title: 概要
---

- ゲーデル番号付けでは、各記号、公式、および $\mathcal{L}_A$ の導出に、素数のべき乗 (@def:inc-godel-number) による数値が与えられます。コーディングは単射的 (@prop:inc-coding-injective)、プログラムはエンコードおよびデコード (@alg:inc-encode、@alg:inc-decode)、プログラムはコードを通じて導出をチェックします (@prop:inc-derivation-check)。
- ゲーデルの $\beta$ 関数は、$+$ および $\cdot$ のみ (@def:inc-beta、@thm:inc-beta、@alg:inc-beta) の 2 つの数値によって有限シーケンスをコード化します。これにより、式は再帰によって与えられる関数を定義します。
- 式は、$\mathsf{Q}$ がそれぞれの値 (@def:inc-representable) を証明するときの $\mathsf{Q}$ の関数を表します。それぞれの計算可能な関数とそれぞれの決定可能なセットは表現可能です (@prop:inc-representability、述べ、F5 で証明)。
- 対角補題は、各 $\psi(y)$ に対して、$\mathsf{Q} \vdash \sigma \leftrightarrow \psi(\overline{\ulcorner \sigma \urcorner})$ (@thm:inc-diagonal) を含む文 $\sigma$ を与えます。
- $\mathfrak{N}$ の真実は、$\mathfrak{N}$ (@thm:inc-tarski) では定義できません。
- 第一不完全性定理: $\mathsf{Q}$ を含み、決定可能な公理セットを持つ一貫した理論は、その文 $G_T$ (これが真である) を証明せず、$\omega$ に一貫性のある理論はそれを反駁しません (@thm:inc-first)。 Rosser の文章 (@cor:inc-rosser) との一貫性は十分です。
- 第 2 不完全性定理: 導出可能条件 (@prop:inc-derivability-conditions) では、$\mathsf{PA}$ を含み、決定可能な公理セットを持つ一貫した理論は、$\mathrm{Con}_T$ (@thm:inc-second) を証明できません。
- $\mathsf{Q}$ を含む一貫した理論の証明性は決定不可能であり、$\mathcal{L}_A$ (@cor:inc-church) の妥当性も決定できません。
