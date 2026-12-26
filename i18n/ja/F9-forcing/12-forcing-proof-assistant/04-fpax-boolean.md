---
title: ブール値を含むセット
---

2 つの原子を含む代数 $\mathbb{B} = \{0, a, b, 1\}$ を考えてみましょう。したがって、$b = \neg a$ となります。ここで再び木を描画し、各エッジに $\mathbb{B}$ の要素を書き込みます。 @fig:fpax-boolean-tree のように、$\sigma = \{(\emptyset, a)\}$、$\check{1} = \{(\emptyset, 1)\}$、$\tau = \{(\emptyset, 1), (\check{1}, b)\}$ とします。エッジとは、「$\emptyset$ は $\sigma$ の要素であり、値は $a$ である」という約束です。 $\sigma$ は $\tau$ の要素ですか?

::: figure fig:fpax-boolean-tree {fig=f9-fpax-boolean-tree width=0.7}
代数 $\{0, a, b, 1\}$ 上の名前 $\sigma$ および $\tau$。各要素の値はその端にあります。 $\check{1}$ の下にはもう 1 つのエッジがあります。
:::

$a$ と $b$ という 2 つの世界を考えてみましょう。 $a$ の世界では、$\sigma$ と $\tau$ は両方とも $\{\emptyset\}$ なので、$\sigma \notin \tau$ になります。 $b$ の世界には $\sigma = \emptyset$ と $\tau = \{\emptyset, 1\}$ があるので、$\sigma \in \tau$ になります。ステートメント $\sigma \in \tau$ には値 $b$ が必要です。このセクションでは、$\mathbb{B}$ の計算によって値を求めます。これは、世界が存在しない原子のない代数にも機能します。

## 定義

$\mathbb{B}$ を $0 \ne 1$ を含む完全なブール代数 (@def:fpos-complete-algebra) とします。 $\neg x \vee y$ を $x \Rightarrow y$ と書きます。常に 1 つのルールが使用されます。
$$ z \le (x \Rightarrow y) \quad \text{if and only if} \quad z \wedge x \le y . $$ {#eq:fpax-implies}
$z \wedge x \le y$の場合は$z = (z \wedge x) \vee (z \wedge \neg x) \le y \vee \neg x$。他の方向も同様です。セクション 4.6 の法則 $x \wedge \bigvee S = \bigvee \{x \wedge s : s \in S\}$ も使用します。

::: definition def:fpax-boolean-valued-model (ブール値モデル)
*$\mathbb{B}$-name* は $(\pi, a)$ のペアのセットで、$\pi$ は $\mathbb{B}$-name と $a \in \mathbb{B}$ です。すべての $\mathbb{B}$ 名のクラスは $\mathbf{V}^{\mathbb{B}}$ です。 $\mathbb{B}$ 名の場合、$\mathbb{B}$ の *値* を次のように定義します。
$$ \lVert \pi \in \tau \rVert = \bigvee_{(\rho, b) \in \tau} b \wedge \lVert \pi = \rho \rVert, \qquad \lVert \sigma \subseteq \tau \rVert = \bigwedge_{(\pi, a) \in \sigma} \bigl( a \Rightarrow \lVert \pi \in \tau \rVert \bigr) , $$ {#eq:fpax-values}
そして$\lVert \sigma = \tau \rVert = \lVert \sigma \subseteq \tau \rVert \wedge \lVert \tau \subseteq \sigma \rVert$。論理符号については、$\lVert \bot \rVert = 0$ とし、$\lVert \varphi \to \psi \rVert$ を $\lVert \varphi \rVert \Rightarrow \lVert \psi \rVert$ とし、$\lVert \forall x\, \varphi(x) \rVert$ をすべての $\tau \in \mathbf{V}^{\mathbb{B}}$ にわたる $\lVert \varphi(\tau) \rVert$ の和とします。これらの値を持つクラス $\mathbf{V}^{\mathbb{B}}$ は、$\mathbb{B}$ の **ブール値モデル** です。
:::

他の記号はセクション 12.3 と同様の略語です。これにより、$\lVert \neg \varphi \rVert = \neg \lVert \varphi \rVert$、$\lVert \varphi \wedge \psi \rVert = \lVert \varphi \rVert \wedge \lVert \psi \rVert$、「または」の結合、および $\lVert \exists x\, \varphi(x) \rVert = \bigvee_\tau \lVert \varphi(\tau) \rVert$ が得られます。

*これは明確に定義されていますか?* $\sigma = \tau$ の値には、$\pi, \rho \in \operatorname{dom}(\sigma) \cup \operatorname{dom}(\tau)$ の場合にのみ $\pi = \rho$ の値が必要です。 @eq:fnam-levels のように、2 つのレベルのうち大きい方が小さくなるため、@thm:absm-recursion が適用されます。すべての名前の一致はクラスの一致ですが、値は $\mathbb{B}$ のサブセットを形成し、これはセットです。式のルールは ZFC の外部での再帰です。各式 $\varphi$ は独自の定義可能な関数を取得します。

::: example ex:fpax-membership (σ ∈ τ の値)
上記の名前には 2 つの方程式が必要です。空の名前にはエントリがないため、$\lVert \emptyset \subseteq \sigma \rVert = 1$ および $\lVert \sigma = \emptyset \rVert = \lVert \sigma \subseteq \emptyset \rVert = (a \Rightarrow 0) = b$ となります。 $\check{1}$ の場合、$\lVert \sigma \subseteq \check{1} \rVert = (a \Rightarrow 1) = 1$ と $\lVert \check{1} \subseteq \sigma \rVert = (1 \Rightarrow \lVert \emptyset \in \sigma \rVert) = a$ が得られます。つまり$\lVert \sigma = \check{1} \rVert = a$。今は$\lVert \sigma \in \tau \rVert = (1 \wedge \lVert \sigma = \emptyset \rVert) \vee (b \wedge \lVert \sigma = \check{1} \rVert) = b \vee (b \wedge a) = b$。これが二つの世界が出した答えだ。
:::

型理論では、名前はもう 1 つの機能を備えたツリーであり、各分岐で値を与えます。

```lean
universe u

inductive BSet (B : Type u) : Type (u + 1)
  | mk (ι : Type u) (name : ι → BSet B) (val : ι → B)

namespace BSet

variable {B : Type u} [CompleteBooleanAlgebra B]

def eq : BSet B → BSet B → B
  | mk _ s p, mk _ t q =>
    (⨅ i, p i ⇨ ⨆ j, q j ⊓ (s i).eq (t j)) ⊓ ⨅ j, q j ⇨ ⨆ i, p i ⊓ (s i).eq (t j)

def mem (x : BSet B) : BSet B → B
  | mk _ t q => ⨆ j, q j ⊓ x.eq (t j)

end BSet
```

$B$ に要素 $0$ および $1$ のみがある場合、これは再びセクション 12.2 の定義になります。 @exr:fpax-reflexive の解には、これらのオブジェクトに関する第一定理があります。

## 平等の法則

セクション 12.3 では、平等の法則はルールです。ここで平等とは関数であり、その法則を証明しなければなりません。

::: proposition prop:fpax-bvm-equality (平等の法則)
$\sigma, \tau, \rho$ を $\mathbb{B}$ 名とします。

1. $(\pi, a) \in \sigma$ ごとに $\lVert \sigma = \sigma \rVert = 1$、および $a \le \lVert \pi \in \sigma \rVert$。
2. $\lVert \sigma = \tau \rVert = \lVert \tau = \sigma \rVert$。
3. $\lVert \sigma = \tau \rVert \wedge \lVert \tau = \rho \rVert \le \lVert \sigma = \rho \rVert$。
4. $\lVert \sigma = \tau \rVert \wedge \lVert \sigma \in \rho \rVert \le \lVert \tau \in \rho \rVert$。
5. $\lVert \sigma = \tau \rVert \wedge \lVert \rho \in \sigma \rVert \le \lVert \rho \in \tau \rVert$。
6. 各式 $\varphi(x)$ の $\lVert \sigma = \tau \rVert \wedge \lVert \varphi(\sigma) \rVert \le \lVert \varphi(\tau) \rVert$。他の名前を含めることもできます。
:::

::: proof
*パート 1.* $\sigma$ レベルで帰納法を使用します。 $(\pi, a) \in \sigma$にしましょう。すると仮説では$\lVert \pi = \pi \rVert = 1$なので、$\lVert \pi \in \sigma \rVert \ge a \wedge \lVert \pi = \pi \rVert = a$となります。これが２つ目の主張です。各エントリに $(a \Rightarrow \lVert \pi \in \sigma \rVert) = 1$ が与えられます。つまり$\lVert \sigma \subseteq \sigma \rVert = 1$。

*パート 2.* 定義は対称的です。

*パート 3.* 3 つのレベルのうち最大のレベルで帰納法を使用します。 $c = \lVert \sigma = \tau \rVert \wedge \lVert \tau = \rho \rVert$ にしましょう。 $c \le \lVert \sigma \subseteq \rho \rVert$を表示します。 @eq:fpax-implies によって、各 $(\pi, a) \in \sigma$ に対して $c \wedge a \le \lVert \pi \in \rho \rVert$ を表示する必要があります。 $c \le \lVert \sigma \subseteq \tau \rVert$ から $c \wedge a \le \lVert \pi \in \tau \rVert$ が得られます。これは、$b \wedge \lVert \pi = \upsilon \rVert$ と $(\upsilon, b) \in \tau$ の結合です。したがって、$(\upsilon, b) \in \tau$ ごとに $c \wedge b \wedge \lVert \pi = \upsilon \rVert \le \lVert \pi \in \rho \rVert$ を表示するだけで十分です。 $c \le \lVert \tau \subseteq \rho \rVert$ から $c \wedge b \le \lVert \upsilon \in \rho \rVert$ が得られます。したがって、
$$ c \wedge b \wedge \lVert \pi = \upsilon \rVert \le \bigvee_{(\xi, d) \in \rho} d \wedge \lVert \pi = \upsilon \rVert \wedge \lVert \upsilon = \xi \rVert \le \bigvee_{(\xi, d) \in \rho} d \wedge \lVert \pi = \xi \rVert = \lVert \pi \in \rho \rVert . $$
2 番目のステップは、$\pi, \upsilon, \xi$ の帰納仮説です。つまり、$c \le \lVert \sigma \subseteq \rho \rVert$。 $\sigma$ と $\rho$ を交換すると、パート 2 まで $c$ は同じままで、$c \le \lVert \rho \subseteq \sigma \rVert$ になります。

*パート 4.* 左側は要素 $a \wedge \lVert \tau = \sigma \rVert \wedge \lVert \sigma = \pi \rVert$ と $(\pi, a) \in \rho$ の結合です。パート 3 までに、それぞれは最大でも $a \wedge \lVert \tau = \pi \rVert \le \lVert \tau \in \rho \rVert$ になります。

*パート 5.* 左側は要素 $\lVert \sigma = \tau \rVert \wedge a \wedge \lVert \rho = \pi \rVert$ と $(\pi, a) \in \sigma$ の結合です。ここでは、$\lVert \sigma \subseteq \tau \rVert$ の定義により $\lVert \sigma = \tau \rVert \wedge a \le \lVert \pi \in \tau \rVert$ となります。パート 4、$\lVert \rho = \pi \rVert \wedge \lVert \pi \in \tau \rVert \le \lVert \rho \in \tau \rVert$ による。

*パート 6.* 式には帰納法を使用します。 $e = \lVert \sigma = \tau \rVert$ にしましょう。式 $\bot$ の両側に値 $0$ があります。 $x \in \rho$、$\rho \in x$、$x = \rho$、および $\rho = x$ の場合、クレームはパート 2 ～ 5 のいずれかになります。$x \in x$ と $x = x$ では、1 つの場所を順番に置き換えます。

$\varphi \to \psi$ の場合は $c = e \wedge \lVert \varphi(\sigma) \to \psi(\sigma) \rVert$ とします。 $\varphi$ の仮説では、$\sigma$ と $\tau$ を交換すると、$c \wedge \lVert \varphi(\tau) \rVert \le \lVert \varphi(\sigma) \rVert$ が得られます。つまり$c \wedge \lVert \varphi(\tau) \rVert \le \lVert \psi(\sigma) \rVert \wedge e \le \lVert \psi(\tau) \rVert$。ここでは @eq:fpax-implies を使用します。

$\forall y\, \varphi(y, x)$ の場合、仮説は、$y$ の代わりに $\pi$ という名前ごとに当てはまります。したがって、$e \wedge \bigwedge_\pi \lVert \varphi(\pi, \sigma) \rVert$ はそれぞれの $\lVert \varphi(\pi, \tau) \rVert$ の下にあり、したがってそれらの出会いの下にあります。
:::

名前によって制限される量化子には、名前のエントリのみが必要です。

::: lemma lem:fpax-bounded (有界数量指定子)
各式 $\varphi(x)$ および各 $\mathbb{B}$ 名 $\sigma$ について、
$$ \lVert \exists x \in \sigma\ \varphi(x) \rVert = \bigvee_{(\pi, a) \in \sigma} a \wedge \lVert \varphi(\pi) \rVert, \qquad \lVert \forall x \in \sigma\ \varphi(x) \rVert = \bigwedge_{(\pi, a) \in \sigma} \bigl( a \Rightarrow \lVert \varphi(\pi) \rVert \bigr) . $$
:::

::: proof
最初の値は $\bigvee_\rho \lVert \rho \in \sigma \rVert \wedge \lVert \varphi(\rho) \rVert$ で、すべての名前は $\rho$ です。エントリの名前 $\rho = \pi$ は、$a \le \lVert \pi \in \sigma \rVert$ であるため、「$\ge$」になります。 「$\le$」の場合、$\rho$ を任意の名前にします。次に、$\lVert \rho \in \sigma \rVert \wedge \lVert \varphi(\rho) \rVert$ は、$a \wedge \lVert \rho = \pi \rVert \wedge \lVert \varphi(\rho) \rVert$ と $(\pi, a) \in \sigma$ の結合です。それぞれは、@prop:fpax-bvm-equality のパート 6 までに最大でも $a \wedge \lVert \varphi(\pi) \rVert$ です。 2 番目の式は、$\neg \varphi$ の最初の式の後に続きます。 @exr:fpax-boundedを参照してください。
:::

したがって、$\lVert \sigma \subseteq \tau \rVert$ は式 $\forall x \in \sigma\ (x \in \tau)$ の値であり、表記は一貫しています。

## 第5章の名前

@def:fnam-name の $\mathbb{P}$ 名は、条件 $p$ を持つ $(\pi, p)$ のペアのセットです。 $\mathbb{B}$ 名には、$p$ の代わりに $\mathbb{B}$ の要素があります。次に、@thm:fpos-completion のマップ $e: \mathbb{P} \to \mathbb{B}$ を使用して $\mathbb{B} = \operatorname{RO}(\mathbb{P})$ とします。 $\mathbb{P}$ という名前の場合は、$\sigma$ を $\sigma^e = \{(\pi^e, e(p)) : (\pi, p) \in \sigma\}$ にします。逆の方向では、$\mathbb{B}$ 名 $\sigma$ は、$\mathbb{P}$ 名 $\sigma_- = \{(\pi_-, p) : (\pi, a) \in \sigma,\ e(p) \le a\}$ を与えます。 1 つの要素 $a$ は、少なくとも $a$ を約束するすべての条件のセットになります。

::: proposition prop:fpax-forcing-values (強制と価値観)
$\mathbb{P}$ を強制法ポーズセット $\mathbb{B} = \operatorname{RO}(\mathbb{P})$ とし、$\varphi(\sigma)$ を $\mathbb{P}$ 名 $\sigma$ を含む式とする。それから

1. $e(p) \le \lVert \varphi(\sigma^e) \rVert$ の場合に限り、$p \Vdash^* \varphi(\sigma)$。
2. $\lVert \varphi(\sigma^e) \rVert$ は、すべての $e(p)$ と $p \Vdash^* \varphi(\sigma)$ を結合したものです。
:::

$\varphi$ のいくつかの名前にも同じことが当てはまります。 @def:fnam-star の句では、値に結合がある場合は「$p$ 以下に密」、符号 $\Rightarrow$ がある場合は「$q \le p$ ごとに」と表示されます。 $\mathbb{B}$ の各要素はその下の $e(p)$ の結合であるため、パート 2 はパート 1 の続きです。完全な証拠は @exr:fpax-supremum です。 $M[G]$ のステートメントの場合、結果は @prop:fnam-boolean-rules のパート 1 としてわかります。 @fig:fpax-dictionary は単語を比較します。

::: figure fig:fpax-dictionary {fig=f9-fpax-dictionary width=0.9}
第5章の言葉とこの節の言葉。最後の行にはパートナーがありません。ブール値モデルでは誰もフィルターを選択しません。
:::

最後の行が主な違いです。クラス $\mathbf{V}^{\mathbb{B}}$ は可算モデル $M$ を必要とせず、$a$ と $\neg a$ のどちらかを決定しません。

## プログラム

有限代数を通じて、有限名のすべての値を計算できます。

::: algorithm alg:fpax-values (有限代数上のブール値)
入力: 有限ブール代数上の有限 $\mathbb{B}$ 名前 $\sigma$ および $\tau$。出力: $\sigma = \tau$ および $\sigma \in \tau$ の値。

1. $\sigma \in \tau$ の場合: $v = 0$ から始めます。各 $(\rho, b) \in \tau$ について、$v$ を $v \vee (b \wedge \lVert \sigma = \rho \rVert)$ に置き換えます。
2. $\sigma \subseteq \tau$ の場合: $v = 1$ から始めます。各 $(\pi, a) \in \sigma$ について、$v$ を $v \wedge (a \Rightarrow \lVert \pi \in \tau \rVert)$ に置き換えます。
3. $\sigma = \tau$ の場合: $\sigma \subseteq \tau$ と $\tau \subseteq \sigma$ の値の一致を取ります。
:::

プログラムは`examples/F9/boolean`にあります。代数の要素をアトムのセットとして数値のビットに格納します。その関数 `All` および `Some` は、@lem:fpax-bounded の 2 つの値を計算します。

```go file=examples/F9/boolean/boolean.go region=values
// Eq gives the value of the statement s = t.
func (B Algebra) Eq(s, t Name) uint64 { return B.Sub(s, t) & B.Sub(t, s) }

// Sub gives the value of the statement that each element of s is an element of t.
func (B Algebra) Sub(s, t Name) uint64 {
    return B.All(s, func(x Name) uint64 { return B.In(x, t) })
}

// In gives the value of the statement s in t.
func (B Algebra) In(s, t Name) uint64 {
    return B.Some(t, func(x Name) uint64 { return B.Eq(s, x) })
}
```

テストでは、@prop:fpax-bvm-equality の法則をチェックします。 2 番目のテストでは、セクション 5.9 の 5 つの条件を持つポーズを取得します。このポーズの完成には 3 つのアトムが含まれます。アトムがステートメントの値に含まれるのは、セクション 5.9 のプログラムがこのアトムの汎用フィルターに対してステートメントが true であると判断した場合のみです。

::: check chk:fpax-boolean
1. @ex:fpax-membership の名前について $\lVert \emptyset \in \sigma \rVert$ と $\lVert \tau = \check{1} \rVert$ を計算します。
2. $\lVert \rho = \emptyset \rVert = 1$ で $\mathbb{B}$ 名 $\rho \ne \emptyset$ を検索します。
3. $\mathbb{B} = \{0, 1\}$ にしましょう。名前が表すセットについて説明します。
4. 命題のパート 3 では、なぜ帰納法が $\sigma$ のレベルではなく最大のレベルにあるのでしょうか?
:::
