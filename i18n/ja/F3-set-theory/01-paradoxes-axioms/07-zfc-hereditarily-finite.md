---
title: 遺伝的に有限な集合
---

有限ステップでペアリング、ユニオン、冪集合を使用して、$\emptyset$ からどのセットを構築できますか?このセクションでは、それらすべてについて説明し、それぞれを自然数でコード化し、それらが一緒になって無限大を除く ZFC のすべての公理を満たすことを示します。したがって、無限は他の公理から導かれることはなく、コンピューターはこれらの集合を 1 つの整数として保存できます。

## ステージ

$n$ での再帰によってセット $H_n$ を定義します。
$$ H_0 = \emptyset, \qquad H_{n+1} = \mathcal{P}(H_n) . $$
したがって、@ex:zfc-power-small と同様に、$H_1 = \{\emptyset\}$、$H_2 = \{\emptyset, \{\emptyset\}\}$、$H_3 = \{\emptyset, \{\emptyset\}, \{\{\emptyset\}\}, \{\emptyset, \{\emptyset\}\}\}$ となります。セット $H_n$ には $t(n)$ 要素があり、$t(0) = 0$ と $t(n + 1) = 2^{t(n)}$ です。数値 $t(n)$ は $0, 1, 2, 4, 16, 65536$ で、$t(6) = 2^{65536}$ の 10 進数は 19729 桁です。

::: definition def:zfc-hereditarily-finite (遺伝的に有限な集合)
ある自然数 $n$ に対する $x \in H_n$ の場合、集合 $x$ は **遺伝的に有限な集合** です。遺伝的に有限な集合のクラスに対して $\mathrm{HF}$ と書きます。
:::

::: lean def:zfc-hereditarily-finite
:::

名前にはこんな理由があるんです。各 $H_n$ は有限であるため、遺伝的に有限である各集合も有限です。その要素は $H_{n-1}$ にあるため、それらも有限です。以下同様です。逆に、基礎のもとでは、集合が有限であるとき、その要素が有限であるとき、集合の要素が有限であるとき、まさにその集合は遺伝的に有限です (@exr:zfc-hf-finite)。無限公理により、$\mathrm{HF} = \bigcup \{H_n : n \in \omega\}$は置換と和集合で集合となります。第 10 章では $V_\omega$ と呼ばれています。

::: lemma lem:zfc-stages (ステージが成長していく)
各 $n$:

1. $H_n \subseteq H_{n+1}$;
2. $x \in H_n$ および $y \in x$ の場合は、$y \in H_n$。
3. $x \subseteq H_n$の場合は$x \in H_{n+1}$。
:::

::: proof
パート 3 は、$H_{n+1}$ の定義です。パート 1 とパート 2 を $n$ の帰納法によって一緒に証明します。 $n = 0$ の場合、$H_0$ は空であるため、証明するものは何もありません。 $n$ の両方の部分を想定します。 $x \in H_{n+1}$ とすれば、$x \subseteq H_n$ になります。 $n$、$x \subseteq H_{n+1}$、つまり $x \in H_{n+2}$ のパート 1 による。 $n + 1$のパート1です。 $y \in x$の場合は$y \in H_n \subseteq H_{n+1}$。 $n + 1$のパート2です。
:::

::: lean lem:zfc-stages
:::

パート 2 では、遺伝的に有限な集合の要素は遺伝的に有限になります。このプロパティを持つクラスは *推移的* です。第 2 章では推移集合を主要なツールとします。

## アッカーマンのコーディング

各自然数 $n$ には一意の 2 進展開 $n = \sum_{i \in B(n)} 2^i$ があり、$B(n)$ は $n$ の 1 ビットの位置の有限セットです。たとえば、$11 = 2^0 + 2^1 + 2^3$ 以降は $B(11) = \{0, 1, 3\}$ になります。各 $i \in B(n)$ の $i < 2^i \le n$ であるため、$B(n)$ の各要素は $n$ より小さくなります。したがって、強力な再帰によってセット $d(n)$ を定義できます。
$$ d(n) = \{d(i) : i \in B(n)\} . $$
次に、$B(0)$ が空なので $d(0) = \emptyset$、そして $d(1) = \{d(0)\} = \{\emptyset\}$。次は$d(2) = \{d(1)\} = \{\{\emptyset\}\}$、$d(3) = \{d(0), d(1)\} = \{\emptyset, \{\emptyset\}\}$、$d(11) = \{d(0), d(1), d(3)\} = \{\emptyset, \{\emptyset\}, \{\emptyset, \{\emptyset\}\}\}$。 @fig:zfc-hf-trees は、$d(0)$ から $d(15)$ までのセットをツリーとして描画します。

::: figure fig:zfc-hf-trees {fig=f3-zfc-hf-trees width=0.95}
$d(0)$ から $d(15)$ をツリーとして設定します。ノードの子はその要素であり、子のないノードは $\emptyset$ です。各ツリーの下には、10 進数および 2 進数のコード $n$ があります。 $n$ の 1 ビットは子に名前を付けます。$n$ のビット $i$ が 1 のとき、$n$ のツリーは子として $i$ のツリーを持ちます。
:::

::: theorem thm:zfc-ackermann (アッカーマンのコーディング)
マップ $d$ は、$\mathbb{N}$ から $\mathrm{HF}$ への全単射です。その逆 $c$ は次の条件を満たします。
$$ c(x) = \sum_{y \in x} 2^{c(y)} $$
$x \in \mathrm{HF}$ごとに。遺伝的に有限の $x$ および $y$ の場合、$c(x)$ のビット $c(y)$ が 1 のときは $y \in x$、その後は $c(y) < c(x)$ になります。 $H_n$のセットは$\{d(i) : i < t(n)\}$となります。
:::

::: proof
*$d$ は単射です。* $k$ について強い帰納法で示します。$\max(m, n) = k$ と $d(m) = d(n)$ の場合は、$m = n$ です。 $i \in B(m)$にしましょう。次に、$d(i) \in d(m) = d(n)$、つまり $j \in B(n)$ の場合は $d(i) = d(j)$ になります。 $i$ と $j$ は両方とも $k$ より小さいため、帰納法仮説により $i = j$ になります。ということで$B(m) \subseteq B(n)$。同じく$B(n) \subseteq B(m)$。したがって、$m$ と $n$ は同じバイナリ展開を持ち、$m = n$ になります。

*$d$のイメージ* $k$の帰納法により、$H_k = \{d(i) : i < t(k)\}$を示します。 $k = 0$ の場合、両側は空です。 $k$ のクレームを想定します。 $n < t(k + 1) = 2^{t(k)}$にしましょう。次に、$B(n) \subseteq \{0, \dots, t(k) - 1\}$、つまり仮説により $d(n) \subseteq H_k$、そして $d(n) \in H_{k+1}$ となります。逆に$x \in H_{k+1}$とすれば$x \subseteq H_k$となります。 $d$ は関数であるため、各 $y \in x$ は 1 つの $i_y < t(k)$ に対して $d(i_y)$ であり、$i_y$ の数値は $y$ ごとに異なります。 $n = \sum_{y \in x} 2^{i_y}$にしましょう。続いて$n < 2^{t(k)}$、$B(n) = \{i_y : y \in x\}$、$d(n) = x$。

したがって、$t(k) \to \infty$ と $d$ は全単射であるため、$d$ は $\mathbb{N}$ を $\mathrm{HF}$ にマッピングします。 $c$ をその逆数とします。 $x = d(n)$ の場合、セット $B(n)$ は $\{c(y) : y \in x\}$ となり、$c(x)$ の式とメンバーシップのルールが得られます。 $y \in x$の場合は$c(y) < 2^{c(y)} \le c(x)$。
:::

メンバーシップ ルールにより、$\mathrm{HF}$ が算術演算に変換されます。 $y \in x$ の関係は「$c(x)$ のビット $c(y)$ が 1」となり、コンピュータはこれを 1 シフトでテストします。アッカーマンは、1937 年に集合論 [@ackermann1937] の一貫性に関する論文でこのコーディングを導入しました。

::: example ex:zfc-codes (小集合のコード)
$\{\emptyset, \{\{\emptyset\}\}\}$のコードは$c(\{\{\emptyset\}\}) = 2^{c(\{\emptyset\})} = 2^1$なので$2^{c(\emptyset)} + 2^{c(\{\{\emptyset\}\})} = 2^0 + 2^2 = 5$となります。逆方向では $13 = 2^0 + 2^2 + 2^3$ なので、$d(13) = \{d(0), d(2), d(3)\} = \{\emptyset, \{\{\emptyset\}\}, \{\emptyset, \{\emptyset\}\}\}$ になります。 $H_n$のコードは$\sum_{i < t(n)} 2^i = 2^{t(n)} - 1 = t(n+1) - 1$なので、$H_0, \dots, H_4$のコードは$0, 1, 3, 15, 65535$となります。
:::

## プログラムとしてのコーディング

2 つのマップ $c$ と $d$ は、ツリーとビットの再帰です。

::: algorithm alg:zfc-ackermann (アッカーマンコーディング)
1. エンコード($x$): $n = 0$ にします; $x$ の各要素 $y$: $n$ のビット エンコード($y$) を 1 に設定します。 $n$を返す
2. デコード($n$): $x = \emptyset$ にします; $n$ のビット $i$ が 1 に等しい各 $i$ に対して、decode($i$) を $x$ に追加します。 $x$を返す
:::

コードは急速に成長するため、パッケージ example/F3/hfset は、セットを `Tree` として、その要素のスライスを、コードを `*big.Int` として保存します。すでに設定されているビットを設定しても何も起こらないため、拡張性の必要に応じて、2 回リストされた要素は 1 回としてカウントされます。

```go file=examples/F3/hfset/hfset.go region=encode
n := new(big.Int)
for _, y := range t {
    c := Encode(y)
    if !c.IsInt64() || c.Int64() > 1<<30 {
        panic("hfset: a member has a code too large for a bit position")
    }
    n.SetBit(n, int(c.Int64()), 1) // add 2^code(y), once for each member
}
return n
```

```go file=examples/F3/hfset/hfset.go region=decode
t := Tree{}
for i := 0; i < n.BitLen(); i++ {
    if n.Bit(i) == 1 {
        t = append(t, Decode(big.NewInt(int64(i)))) // bit i is set: the set with code i is a member
    }
}
return t
```

セクション 1.3 と 1.4 の演算は、コードに対するビット演算になります。 $2^{64}$ 以下のコードは `uint64` に適合し、その要素のコードは 64 以下です。

::: algorithm alg:zfc-hf-ops (コードの操作)
1. メンバーシップ: $x$ のビット $y$ が 1 の場合、$y \in x$
2. ペア: $\{a, b\}$ にはコード $2^a \mathbin{|} 2^b$ があり、$|$ はビット単位または
3. Union: $\bigcup x$ にはコード $y_1 \mathbin{|} \dots \mathbin{|} y_k$ があり、$y_1, \dots, y_k$ は $x$ の要素です。
4. 分離: $\{y \in x : p(y)\}$ には、$p$ が 0 に設定された失敗したビット $y$ を持つ $x$ のコードがあります。
5. 冪集合: $\mathcal{P}(x)$ には、$s \mathbin{\&} x = s$ を含むすべての $s$ にわたるコード $\sum 2^s$ があります。ここで、$\&$ はビット単位であり、
:::

$y_i$ のビットが $y_i$ の要素であるため、ステップ 3 が成り立ちます。したがって、結果のビットは、それが $x$ の一部の要素の要素であるときに正確に設定されます。 $x$ のサブセットは、そのビットが $x$ のビットの一部であるコードであるため、ステップ 5 が成立します。プログラムは、$x$ から 0 までの各サブマスクを 1 回ずつ与えるルール $s \mapsto (s - 1) \mathbin{\&} x$ を使用して、これらのサブマスクを実行します。

```go file=examples/F3/hfset/hfset.go region=union
var u uint64
for _, y := range Members(x) {
    u |= y // the bits of y are the members of y
}
return u
```

```go file=examples/F3/hfset/hfset.go region=power
p := new(big.Int)
for s := x; ; s = (s - 1) & x { // the subsets s of x, from x down to 0
    p.SetBit(p, int(s), 1)
    if s == 0 {
        break
    }
}
return p
```

テストでは、すべてのコード $x < 2^{12}$ が $\lvert \mathcal{P}(x) \rvert = 2^{\lvert x \rvert}$ であること、および要素のリストとその繰り返しによるシャッフルが同じコードを与えることを確認します。また、空ではない各コードに $\in$-minimal 要素 (最下位ビット) があることもチェックします。最後に、$H_0, \dots, H_4$ のコードを計算します。$H_4$ のコードは $65535$ で、$H_5$ のコードは $65536$ ビットを持ちます。

## 無限を除くすべての公理のモデル

各量化子 $\forall x$ および $\exists x$ の範囲が遺伝的に有限な集合にのみ及ぶ場合に、式が $\mathrm{HF}$ に *成り立つ* と言います。これは、F2 の一階論理の意味での構造 $(\mathrm{HF}, \in)$ の真理と同じです。

::: theorem thm:zfc-hf-model (モデルとしての遺伝的に有限な集合)
無限大を除く ZFC の各公理は $\mathrm{HF}$ で成り立ちます。無限公理の否定は $\mathrm{HF}$ で成り立ちます。
:::

::: proof
@lem:zfc-stages と @thm:zfc-ackermann を使用します。遺伝的に有限集合の要素は遺伝的に有限であり、有限集合 $x \subseteq \mathrm{HF}$ は $\mathrm{HF}$ 内にあります。各要素はいくつかの $H_{n}$ 内にあり、それらのすべてより大きい $n$ を取り、次に $x \subseteq H_n$ となるため、$x \in H_{n+1}$ になります。

*拡張性。* $x, y \in \mathrm{HF}$ が同じ遺伝的に有限な要素を持っている場合、それらの要素はすべて遺伝的に有限であるため、同じ要素を持ちます。つまり、$x = y$。

*分離。* $x \in \mathrm{HF}$ と式 $\varphi$ の場合、集合 $\{y \in x : \varphi(y) \text{ holds in } \mathrm{HF}\}$ は $\mathrm{HF}$ の有限部分集合であるため、$\mathrm{HF}$ に含まれます。

*ペアリング、ユニオン、冪集合。* $a, b \in \mathrm{HF}$ の場合、セット $\{a, b\}$ は $\mathrm{HF}$ の有限サブセットです。 $x \in \mathrm{HF}$ の場合、集合 $\bigcup x$ は遺伝的に有限な集合の有限集合の有限和集合であるため、$\mathrm{HF}$ になります。 $x \subseteq H_n$ の場合、$x$ の各サブセットは $H_{n+1}$ にあるため、$\mathcal{P}(x) \subseteq H_{n+1}$ と $\mathcal{P}(x) \in H_{n+2}$ になります。いずれの場合も、公理が要求する集合は実際の集合であり、$\mathrm{HF}$ にあります。

*置換。* 量化子の範囲が $\mathrm{HF}$ を超える場合、$\psi$ で $x \in \mathrm{HF}$ のクラス関数 $F$ を定義します。 $y \in x$ の値 $F(y)$ は遺伝的に有限であり、その数も有限です。したがって、$F[x]$ は $\mathrm{HF}$ の有限サブセットであり、$\mathrm{HF}$ 内にあります。

*基礎。* $x \in \mathrm{HF}$ を空ではないものとし、$y$ をコードが最も少ない要素とします。 $z \in y \cap x$ の場合は、@thm:zfc-ackermann の $c(z) < c(y)$ になります。これは、$y$ の選択と矛盾します。つまり$y \cap x = \emptyset$。

*選択* $\mathcal{F} \in \mathrm{HF}$ を空でないセットのセットとする。 $f(X)$ をコードが最も少ない $X$ の要素とする。関数 $f$ は、遺伝的に有限な集合の順序付きペアの有限集合です。第 2 章のペアでは、そのような各ペアは $\mathrm{HF}$ にあるため、$f \in \mathrm{HF}$ になります。

*無限は失敗します。* 帰納集合にはさまざまな集合 $\emptyset, S(\emptyset), S(S(\emptyset)), \dots$ (@exr:zfc-successors-differ) が含まれるため、無限になります。遺伝的に有限な各集合は有限であるため、帰納的なものはありません。
:::

::: lean thm:zfc-hf-model
:::

したがって、ZFC が矛盾しない場合、無限大のない ZFC の公理は無限大を証明しません。そうであれば、無限大が偽である $\mathrm{HF}$ 内でも証明が機能し、ZFC は矛盾を証明することになります。この意味で、無限は有限を超えて集合論を導く 1 つの公理です。他の公理は、有限集合から有限集合を構築するだけです。

::: check chk:zfc-hereditarily-finite
1. $d(6)$ と $d(9)$ を計算し、$\{\{\emptyset\}, \{\emptyset, \{\emptyset\}\}\}$ のコードを見つけます。
2. コード 11 のセットには、どの要素がコードとして含まれていますか?その組合の規約は何ですか?
3. $\omega$ が $\mathrm{HF}$ にないのはなぜですか?
:::
