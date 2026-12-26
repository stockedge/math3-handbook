---
title: 概要
---

- 互いに還元する集合は次数を形成します。 m 次数は部分的に順序付けされており、結合 $A \oplus B$ が最小の上限を与え、$\deg_m(K)$ が最大になります。 m度(@def:tdeg-m-degree、@prop:tdeg-m-order)。
- クリエイティブ セットは C.E. です。生産的な補完物を設定します。 $K$ と一貫した c.e. の定理$\mathsf{Q}$ を含む理論は独創的です (@def:tdeg-creative、@prop:tdeg-k-creative、@prop:tdeg-theory-creative)。
- Myhill: クリエイティブ セットは $1$ 完全であり、$1$ に相当するセットは前後関係によって計算上同型です。したがって、すべてのクリエイティブ セットは $K$ (@thm:tdeg-myhill-creative、@thm:tdeg-myhill-isomorphism、@prop:tdeg-creative-iso) のコピーになります。
- Post の単純なセットは、つまり、決定不可能であり、創造的ではありません (@alg:tdeg-simple、@thm:tdeg-post-simple、@prop:tdeg-simple-not-creative)。
- チューリング次数には、最小要素 $\mathbf{0}$、結合、およびジャンプがあります。各次数は可算であり、数えられないほど多くあります (@def:tdeg-turing-degree、@prop:tdeg-uncountable)。
- Kleene と Post: オラクル $\emptyset'$ による有限拡張機能は、$\mathbf{0}'$ (@thm:tdeg-kleene-post、@alg:tdeg-kleene-post) よりも低いレベルで比類のないレベルを構築します。
- フリードベルグとムシュニク：有限の負傷を伴う優先建設により、比類のないCEが構築されます。これはポストの問題 (@thm:tdeg-friedberg-muchnik、@alg:tdeg-friedberg-muchnik、@prop:tdeg-finite-injury) の答えになります。
- C.E.度は、どの西暦でも密度が高くなります。 $\mathbf{0}$ より上の度で分割され、最小限のペアが存在します (@thm:tdeg-sacks、@thm:tdeg-minimal-pair)。

|記号 |意味 |セクション |
| --- | --- | --- |
| $A \equiv_m B$ | $A \le_m B$ および $B \le_m A$、m 相当 | |
| $A \equiv_1 B$ | $A \le_1 B$ および $B \le_1 A$ | |
| $\deg_m(A)$ | $A$ の m 次 | |
| $A \oplus B$ |結合、$\{ 2x : x \in A \} \cup \{ 2x + 1 : x \in B \}$ | |
| $\mathrm{Thm}_T$ | $T$ の定理のコード | |
| $W_{e, s}$ | $s$ ステップ内で $P_e$ が停止する $x < s$ | |
| $\deg(A)$ | $A$ のチューリング次数 | |
| $\mathbf{0}$、$\mathbf{0}'$ | $\emptyset$ と $\emptyset'$ の次数 | |
| $\mathbf{a} \vee \mathbf{b}$ | 2 度の結合 | @sec:tdeg-degrees |
| $\varphi^\tau_e$ |文字列 $\tau$ | の答えを含む、Oracle プログラム $e$ の部分関数。 |
| $\varphi^Y_e(x)[s]$ |最大 $s$ ステップの Or​​acle $Y$ を使用して、$x$ 上で Oracle プログラム $e$ を実行します。 @sec:tdeg-friedberg-muchnik |
