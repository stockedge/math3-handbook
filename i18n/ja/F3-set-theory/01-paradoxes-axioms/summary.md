---
title: 概要
---

- 「各プロパティがセットを定義する」という素朴な理解は誤りです。ラッセルの集合 $\{x : x \notin x\}$ は矛盾を与えますが、カントールの全集合のパラドックスも同じ議論です。公理では、存在するセット $A$ 内でのみ $\{x \in A : \varphi(x)\}$ を許可します。
- 集合論の言語には $\in$ と $=$ (@def:zfc-formula) しかありません。クラスは、1 つの自由変数 (@def:zfc-class) を持つ式です。同じ要素を持つ集合のないクラス ($\mathbf{V}$ や Russell クラスなど) が適切なクラスです。
- 拡張性と分離により、空でない $\mathcal{F}$ (@prop:zfc-intersection-set) に対して、一意の空セット (@prop:zfc-empty-unique)、$A \cap B$、$A \setminus B$、および $\bigcap \mathcal{F}$ が得られます。すべてのセットを含むセットはありません (@thm:zfc-no-universal-set)。
- ペアリング、ユニオン、冪集合により、$\{a, b\}$、$\bigcup A$、$A \cup B$、$\mathcal{P}(A)$が得られます。無限大は帰納集合 (@def:zfc-inductive) を与えるので、$\omega$ になります。
- 置き換えると、クラス関数の下にある集合のイメージは集合(@def:zfc-replacement)であると言えます。 $\emptyset$ で分離を証明し、冪集合でペアリング (@prop:zfc-replacement-separation、@prop:zfc-pairing-from-replacement) を証明します。
- 財団によれば、空ではない各セットには $\in$ 最小要素 (@def:zfc-foundation) が含まれています。したがって、どのセットもそれ自体のメンバーではなく、ループ $a \in b \in a$ (@thm:zfc-no-self-member) もありません。 Choice は、空ではないセットの各セットに選択関数を与えます (@def:zfc-choice)。 ZFとZFCは@def:zfc-zfcのリストです。
- 遺伝的に有限な集合は、$H_0 = \emptyset$、$H_{n+1} = \mathcal{P}(H_n)$ (@def:zfc-hereditarily-finite) 段階の集合です。アッカーマンのマップ $d$ と $d(n) = \{d(i) : \text{bit } i \text{ of } n \text{ is } 1\}$ は、$\mathbb{N}$ から $\mathrm{HF}$ (@thm:zfc-ackermann) への全単射であり、@alg:zfc-ackermann と @alg:zfc-hf-ops はコードで計算されます。 $\mathrm{HF}$ (@thm:zfc-hf-model) では、無限大を除く各公理が成り立ちます。
- Mathlib では、`ZFSet` 型は次の公理を定理として満たします: `ZFSet.ext`、`ZFSet.mem_pair`、`ZFSet.mem_sUnion`、`ZFSet.mem_powerset`、`ZFSet.mem_sep`、`ZFSet.omega_succ`、`ZFSet.regularity`。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathbf{V}$ |すべての集合のクラス | @sec:zfc-language |
| $\{x \in A : \varphi(x)\}$ | $\varphi$ | を満たす $A$ の要素のセット|
| $\bigcap \mathcal{F}$ |空でない集合の集合の積 | @sec:zfc-separation |
| $\bigcup A$ | $A$ | の要素の結合|
| $\mathcal{P}(A)$ | $A$の冪集合 | |
| $S(x)$ |後継品 $x \cup \{x\}$ | |
| $\omega$ |最小帰納集合 | @sec:zfc-infinity-replacement |
| $F[A]$ |クラス関数 $F$ の下のセット $A$ のイメージ | |
| $H_n$ |遺伝的に有限な集合の $n$ 番目の段階 | |
| $\mathrm{HF}$ |遺伝的に有限な集合のクラス | @sec:zfc-hereditarily-finite |
| $d(n)$ |アッカーマン コード $n$ のセット | |
| $c(x)$ |遺伝的に有限な集合のアッカーマン符号 | @sec:zfc-hereditarily-finite |
