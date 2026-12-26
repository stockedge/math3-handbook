---
title: 演習
---

::: exercise exr:zfc-union-power {level=1}
$A = \{\emptyset, \{\emptyset\}, \{\emptyset, \{\emptyset\}\}\}$ と $B = \{\{\emptyset\}, \{\{\emptyset\}\}\}$ とします。各セットを計算し、それをセットにする公理に名前を付けます。

1. $\bigcup A$、$\bigcup B$、$\bigcup \bigcup B$。
2. $A \cap B$、$A \cup B$、$A \setminus B$。
3. $\mathcal{P}(B)$と$\mathcal{P}(\bigcup B)$。
:::

::: exercise exr:zfc-which-sets {level=1}
これらのクラスのうちセットであるのはどれですか?各セットについて、それを与える公理に名前を付けます。適切なクラスごとに、@thm:zfc-no-universal-set またはその証明の引数を使用して理由を説明します。

1. $\{x : x \subseteq \omega\}$。
2. $\{x : x = x\}$。
3. $\{x \in \omega : x \notin x\}$。
4. $\{x : \emptyset \in x\}$。
5. $\{x : x \in a \text{ or } x \in b\}$、$a$ および $b$ セットの場合。
:::

::: exercise exr:zfc-formulas {level=1}
@ex:zfc-abbreviations と同様に、$\in$ および $=$ のみで各ステートメントを式として記述します。

1. $x \subseteq y$。
2. $z = \{x, y\}$。
3. $z = \bigcup x$。
4. $z = \mathcal{P}(x)$。
:::

::: exercise exr:zfc-codes-small {level=1}
@thm:zfc-ackermannを使用してください。

1. $\{\{\emptyset\}, \{\{\emptyset\}\}\}$、$\{\emptyset, \{\emptyset\}, \{\{\emptyset\}\}\}$、$\{\{\emptyset, \{\emptyset\}\}\}$のコードを見つけます。
2. $d(20)$ と $d(100)$ をセットとして記述し、$\emptyset$ と中括弧のみを使用します。
3. 要素がちょうど 2 つあるセット $d(0), \dots, d(15)$ はどれですか?
:::

::: exercise exr:zfc-no-universal {level=2}
$A$をセットとし、$r_A = \{x \in A : x \notin x\}$とします。

1. ラッセルのパラドックスの議論を使って、$r_A \notin A$ を示してください。
2. カントールの定理を使わずに、各集合 $A$ に対して $\mathcal{P}(A) \not\subseteq A$ を推定します。
3. パート 2 から再度 @thm:zfc-no-universal-set を導き出します。
:::

::: exercise exr:zfc-separation-replacement {level=2}
この演習では、@prop:zfc-replacement-separation の証明を見ていきます。

1. $A = \{\emptyset, \{\emptyset\}, \{\{\emptyset\}\}\}$ と $\varphi(x) = (x \ne \emptyset)$ とします。 $a$ を選択し、証明の式 $\psi(x, y)$ を書き、各 $x \in A$ と画像 $F[A]$ の $F(x)$ を計算します。
2. 証明では、$\varphi$ を満たす値 $a$ を選択します。各式 $\varphi$ に同じ固定セット ($\emptyset$ など) を使用できないのはなぜですか?
3. 同じ方法を使用して、$A \setminus B \ne \emptyset$ のときに分離の代わりに置換を使用して、$A \setminus B$ がセットであることを示します。
:::

::: exercise exr:zfc-pairing-replacement {level=2}
この演習は @prop:zfc-pairing-from-replacement に続きます。

1. 拡張性を備えた $\mathcal{P}(\emptyset) = \{\emptyset\}$ と $\mathcal{P}(\{\emptyset\}) = \{\emptyset, \{\emptyset\}\}$ を示します。
2. $\{\emptyset\}$ の置換を使用して、ペアリングせずに、$\{a\}$ が各セット $a$ のセットであることを示します。
3. 命題の証明において、$a = b$のときの画像は何ですか?
4. この証明で $\emptyset$ の存在を与える公理はどれですか?同じ働きをする 2 番目の公理を挙げていただけますか?
:::

::: exercise exr:zfc-no-loops {level=2}
基礎の公理を使用します。

1. $a, b, c$ と $a \in b$、$b \in c$、$c \in a$ のセットが存在しないことを示します。
2. 各 $n \ge 1$ に対して、$a_1 \in a_2 \in \dots \in a_n \in a_1$ とのセット $a_1, \dots, a_n$ が存在しないことを示します。
3. 各セット $x$ の $x \ne \{x\}$ と $x \ne \{\{x\}\}$ を示します。
:::

::: exercise exr:zfc-intersection {level=2}
この演習は @prop:zfc-intersection-set に続きます。

1. $\bigcap \{A, B\} = A \cap B$ を表示します。
2. 各 $X \in \mathcal{F}$ については $\bigcap \mathcal{F} \subseteq X$ を、空ではない各 $\mathcal{F}$ については $\bigcap \mathcal{F} \subseteq \bigcup \mathcal{F}$ を表示します。
3. $\bigcap \mathcal{F}$ の定義式は $\forall y \, (y \in \mathcal{F} \to x \in y)$ です。 $\mathcal{F} = \emptyset$の場合、どのクラスが定義されますか?このクラスはセットですか？
:::

::: exercise exr:zfc-hf-power-code {level=2}
$x \in \mathrm{HF}$ にコード $n = c(x)$ を持たせます。 $m$ の各 1 ビットが $n$ の 1 ビットである場合、$m$ を $n$ の *サブマスク* と呼びます。

1. $c(y)$ が $n$ のサブマスクである場合、$y \subseteq x$ であることを正確に示します。
2. $c(\mathcal{P}(x)) = \sum 2^m$ を推定します。ここで、合計は $n$ のサブマスク $m$ を超えます。
3. $\mathcal{P}(d(3))$ と $\mathcal{P}(d(5))$ のコードを計算し、最初のコードを @ex:zfc-codes と照合します。
:::

::: exercise exr:zfc-rank-codes {level=2 compute=true}
$H_5$ のセットには、@thm:zfc-ackermann によるコード $0$ から $65535$ があります。第 10 章では、それらがランク 4 までの集合であることを示しています。 $x$ の各要素が $x$ の部分集合である場合、集合 $x$ は *推移的* です。

1. $n$ の各 1 ビット $i$ について、$i$ の各 1 ビットが $n$ の 1 ビットである場合に、$d(n)$ が推移的であることを示します。
2. `examples/F3/hfset` パッケージを使用するか、独自のプログラムを使用して、推移集合の 64 の下にあるコードをリストします。
3. $H_4$ と $H_5$ の推移セットをカウントします。
:::

::: exercise exr:zfc-singletons-proper {level=3}
$\mathbf{S} = \{x : \exists y \; x = \{y\}\}$ をすべてのシングルトンのクラスとします。

1. $\mathbf{S}$ がセットの場合、$\bigcup \mathbf{S}$ は各セットを含むセットになることを示します。
2. $\mathbf{S}$ が適切なクラスであると推測します。
3. ちょうど 2 つの要素を持つすべての集合のクラスが適切であることを同じ方法で示します。
:::

::: exercise exr:zfc-successors-differ {level=3}
$s_0 = \emptyset$ と $s_{n+1} = S(s_n) = s_n \cup \{s_n\}$ とします。基礎の公理を使用しないでください。

1. $n$ に対する強い帰納法によって、$s_n = \{s_0, \dots, s_{n-1}\}$ と $s_n$ が正確に $n$ 要素を持っていることを示します。
2. $m \ne n$ は $s_m \ne s_n$ であると推測します。
3. 各帰納集合は無限であると推測します。
:::

::: exercise exr:zfc-hf-finite {level=3}
有限連鎖 $x = y_0 \ni y_1 \ni \dots \ni y_k = y$ 上の各集合 $y$ が有限である場合、集合 $x$ を *第二の意味で遺伝的に有限* と呼びます。第 2 章の事実を使用できます。そのようなチェーン上のセットはセット $T(x)$ を形成し、$T(x)$ にはその各要素の各要素が含まれます。

1. 各 $x \in \mathrm{HF}$ が第 2 の意味で遺伝的に有限であることを示します。
2. 集合 $\{y \in T(x) : y \notin \mathrm{HF}\}$ の基礎の公理を使用して、その逆を証明します。
3. パート 2 はどこにファンデーションを使用しますか?根拠のない理論において、その逆が成り立たない集合がわかりますか?
:::

::: exercise exr:zfc-hf-arith {level=3}
$x, y \in \mathrm{HF}$ をコード $m = c(x)$ および $n = c(y)$ とします。ビットごとの or およびビットごとの and には、$\mathbin{|}$、$\mathbin{\&}$ と書きます。

1. $c(x \cup y) = m \mathbin{|} n$ と $c(x \cap y) = m \mathbin{\&} n$ を表示します。
2. $c(\{x, y\}) = 2^m \mathbin{|} 2^n$ と $c(\bigcup x)$ が $x$ の要素のコードのビットごとの OR であることを示します。
3. $c(S(x)) = m + 2^m$ を表示します。これは $x$ に関するどの事実を使用していますか?
4. $S(d(3))$ と $\bigcup d(11)$ のコードを計算します。
:::

::: exercise exr:zfc-hf-foundation {level=3}
この演習では、コードの代わりにステージ $H_n$ を使用して、基礎が $\mathrm{HF}$ で成り立つことの 2 番目の証明を示します。

1. $x \in \mathrm{HF}$ を空ではないものとし、$n$ を $x \cap H_n \ne \emptyset$ の最小数とする。 $y \in x \cap H_n$ を取得してください。 $y \cap x = \emptyset$ を表示します。
2. 証明ではすべての集合に対して基礎の公理が使用されないことを示します。したがって、$\mathrm{HF}$ は、ある集合がそれ自体のメンバーである理論でも基礎を満たします。
3. $x_0 \in \mathrm{HF}$ を持つ無限シーケンス $x_0 \ni x_1 \ni x_2 \ni \dots$ が存在しないことを示します。
:::

::: exercise exr:zfc-fraenkel {level=4 source=fraenkel1922}
フレンケルは 1922 年に、1908 年のツェルメロの公理によって各集合 $\omega, \mathcal{P}(\omega), \mathcal{P}(\mathcal{P}(\omega)), \dots$ は得られるが、それらすべてを含む集合は得られないことを観察しました。 $W_0 = \omega$、$W_{n+1} = W_n \cup \mathcal{P}(W_n)$、および $\mathbf{M}$ をいくつかの $W_n$ 内のセットのクラスとする。 ZFCで働く。

1. 各 $W_n$ が推移的であることを示します。$W_n$ の各要素は $W_n$ のサブセットです。
2. $\mathbf{M}$ には $\omega$ が含まれ、$a$、$b$、および $x$ が含まれる場合は、$\{a, b\}$、$\bigcup x$、$\mathcal{P}(x)$、および $x$ の各サブセットが含まれることを示します。したがって、分離、ペアリング、結合、冪集合、無限は $\mathbf{M}$ に保持されます。そこには拡張性、基礎、選択も含まれており、これを信頼して受け入れることができます。
3. $\mathcal{P}^n(\omega) \notin W_n$ を帰納法で示します。
4. セット $\{\mathcal{P}^n(\omega) : n \in \omega\}$ は $\mathbf{M}$ にないため、$\mathbf{M}$ での置換は失敗すると推測します。
:::

::: exercise exr:zfc-mirimanoff {level=4 source=mirimanoff1917}
ミリマノフは、各下降チェーン $x = x_0 \ni x_1 \ni x_2 \ni \dots$ が有限である場合、集合を *普通* と呼び、そのようなチェーンの一部が無限である場合には *特別* と呼びました。

1. 普通の集合の各要素は普通であること、およびすべての要素が普通である集合は普通であることを示します。
2. 通常の集合が集合 $\Omega$ を形成すると仮定します。 $\Omega$ が普通であることを示し、$\Omega \in \Omega$ から矛盾を導き出します。これがミリマノフのパラドックスです。
3. 基礎の下では各セットが普通であるため、$\Omega$ がクラス $\mathbf{V}$ になることを示します。この章のどの定理がパート 2 で再度証明されますか?
:::
