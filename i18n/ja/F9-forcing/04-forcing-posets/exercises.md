---
title: 演習
---

これらの演習では、$M$ は ZFC の可算推移モデルです。

::: exercise exr:fpos-fn32-size {level=1}
$\operatorname{Fn}(3, 2)$ に 27 個の条件があることを示します。 $\operatorname{Fn}(n, k)$ には条件がいくつありますか?
:::

::: exercise exr:fpos-no-meet {level=1}
2 つの互換性のある条件が最大公約拡張をもたない 5 つの要素を含む強制法ポーズセットを描画します。
:::

::: exercise exr:fpos-even-size {level=1}
偶数の要素を持つ条件が $\operatorname{Fn}(\omega, 2)$ で密な集合を形成することを示します。セットは開いていますか？
:::

::: exercise exr:fpos-minimal-conditions {level=1}
$\mathbb{P}$ を、$p \le q$ と $q \le p$ が $p = q$ を与える有限強制法ポーズセットとする。条件自体がそれを拡張するだけの場合、条件は *最小* です。各密集合にすべての最小条件が含まれていること、および最小条件が密集合を形成していることを示します。
:::

::: exercise exr:fpos-minimal {level=2}
$p$を強制法ポーズセット$\mathbb{P}$の条件とする。

1. $p$ 自体のみが $p$ を拡張するとします。 $\{q : p \le q\}$ がすべての密集合を満たすフィルターであることを示します。
2. $p$ には互換性のない拡張子が 2 つもないと仮定します。 $\{q : q \text{ is compatible with } p\}$ についても同様に表示します。
:::

::: exercise exr:fpos-no-full-generic {level=2}
モデル $M$ を使用せずに、$\operatorname{Fn}(\omega, 2)$ のフィルターがすべての密集合を満たさないことを示します。
:::

::: exercise exr:fpos-values-on-set {level=2}
$J \in M$ に少なくとも 2 つの要素があり、$g: \omega \to J$ が $M$ 上の $\operatorname{Fn}(\omega, J)$ に対する汎用フィルターの関数であるとします。 $A \in M$ を $\omega$ の無限のサブセットとする。 $\{g(n) : n \in A\}$ を見つけます。あなたの答えは無限集合 $A \notin M$ に当てはまりますか?
:::

::: exercise exr:fpos-infinitely-often {level=2}
$g: \omega \to \omega$ を、$M$ 上の $\operatorname{Fn}(\omega, \omega)$ に対する汎用フィルターの関数とします。 $g$ が各値を無限に頻繁に取得することを示します。 $M$ の各 $f: \omega \to \omega$ に対して、$g(n) > f(n)$ を含む $n$ が無限に存在することを示します。
:::

::: exercise exr:fpos-regular-union {level=2}
和集合が正開ではない $\mathbb{R}$ の 2 つの正開集合を見つけます。 $\operatorname{RO}(\mathbb{R})$ への参加は何ですか? $\mathbb{R}$ のどの密なオープン セットが通常オープンですか?
:::

::: exercise exr:fpos-separative-quotient {level=2}
$\mathbb{P}$ を強制法ポーズセットとします。 $p$ の各拡張子が $q$ と互換性がある場合は $p \preceq q$ と書き込み、$p \preceq q$ および $q \preceq p$ の場合は $p \approx q$ と書き込みます。

1. $\preceq$ が帰納的かつ推移的であること、および $p \le q$ が $p \preceq q$ を与えることを示します。
2. $\preceq$ からの順序を持つ $\approx$ のクラスが分離ポーズセットを形成することを示します。これは、$\mathbb{P}$ の *分離商* と呼ばれます。
3. $p$ からそのクラスへのマップが密な埋め込みであることを示します。
:::

::: exercise exr:fpos-same-completion {level=2}
$\operatorname{Fn}(\omega, 2)$ と $\operatorname{Fn}(\omega, \omega)$ が同型補完を持つことを示します。
:::

::: exercise exr:fpos-tree-branch {level=2}
$T \in M$ を、そのメンバーのすべての初期部分を含む自然数の有限シーケンスの空ではないセットとする。順番は@ex:fpos-treeです。各 $s \in T$ に $T$ の 2 つの互換性のない拡張機能があるとします。 $G$ を $M$ ではなく $T$ で汎用にします。 $\bigcup G$ が無限シーケンスであること、その有限の初期部分がすべて $T$ 内にあり、$M$ 内にないことを示します。
:::

::: exercise exr:fpos-almost-disjoint {level=3}
$\omega$ の無限サブセットと $\subseteq$ のポセットが、サイズ $\mathfrak{c}$ のアンチチェーンを持つことを示します。 $\omega$ を可算集合 $2^{<\omega}$ に置き換えることができます。
:::

::: exercise exr:fpos-countable-dense-subset {level=3}
$\mathbb{P}$ を可算高密度サブセット $D$ を持つ分離ポーズセットとする。 $\operatorname{RO}(\mathbb{P})$ が $\mathcal{P}(S)$、$\operatorname{RO}(\operatorname{Fn}(\omega, 2))$、または積 $\mathcal{P}(S) \times \operatorname{RO}(\operatorname{Fn}(\omega, 2))$ と同型であることを示します。ここで、$S$ は空ではない可算集合です。 3 つのケースそれぞれについて例を挙げてください。 $\operatorname{RO}(\mathbb{P})$ の原子とその結合から始めます。
:::

::: exercise exr:fpos-two-colors {level=3}
$A$ と $B$ を、端点のない空ではない可算高密度線形次数とする。どちらの順序でも、各要素は赤または青であり、任意の 2 つの要素の間には赤と青が存在します。色を維持する $A$ から $B$ への同型写像があることを示します。
:::

::: exercise exr:fpos-stone {level=4 source=stone1937}
$B$ を完全なブール代数、$X$ をそのウルトラフィルターのセットとする。 $a \in B$ を $s(a) = \{U \in X : a \in U\}$ にします。 $B$ が $\operatorname{RO}(X)$ と同型であることを示します。

1. @thm:cho-zorn を使用して、各 $a \ne 0$ が限外フィルター内にあることを示します。 @thm:bool-stone を使用して、$s$ が 1 対 1 であり、$\wedge$、$\vee$、および $\neg$ を維持することを示します。
2. セット $s(a)$ が $X$ 上のトポロジの基礎を形成し、それぞれが開いていて閉じていることを示します。このトポロジーでは、$X$ は $B$ の *Stone space* になります。
3. $s$ がポセット $B^+$ の $\operatorname{RO}(X)^+$ への高密度埋め込みであることを示します。
4. @thm:fpos-completion のパート 3 で証明を完了します。 $B$が完成したことをどこで使いますか？
5. $S \subseteq B$ にしましょう。 $s(\bigvee S)$ が $\bigcup \{s(a) : a \in S\}$ のクロージャであることを示します。
:::

::: exercise exr:fpos-maximal-antichains {level=2 compute=true}
$\operatorname{Fn}(3, 2)$ の最大アンチチェーンをリストするプログラムを作成します。 154 個あることを確認し、サイズごとに数えます。一番大きいものはどれくらいの大きさですか？
:::

::: exercise exr:fpos-lean {level=2 lean=true}
Mathlib では、`Order.idealOfCofinals` は、より大きな要素がより多くのことを知っている、数え切れないほど多くの余終集合を満たすイデアルを構築します。逆の順序で $\mathbb{P}$ に使用し、Leanで @lem:fpos-rasiowa-sikorski を証明します。
:::

## それについて話してください

- 1 つの自然数セットが可算モデルのすべての要求を満たせるのに、すべての要求を満たせるわけではない理由を友人に説明してください。
- 一般的な実数には、100 万個の 1 が連続して含まれます。これは特別なことですか？
- *教えてください。* $\operatorname{Fn}(2, 2)$ の 9 つの条件を使用して、アンチチェーン、密なセット、汎用フィルターが何であるかを示します。
- プロジェクト: 一連の自然数に対して 6 つの要求を選択し、それらのすべてを満たす短い条件を手動で見つけます。
