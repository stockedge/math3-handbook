---
title: 多対一の削減
---

第6章では、「$e \in K$は？」という各質問を順番に回して、$K_0$を決定できないことを示しました。 「$\pi(e, e) \in K_0$は？」という質問に答えます。同じ答え(@prop:halt-pairs)。このセクションでは、その種類のマップに名前を付けます。

::: definition def:rice-many-one (多対一および一対一の削減)
$A, B \subseteq \mathbb{N}$ にしましょう。

1. $A$ から $B$ への **多一削減** は、すべての $x$ に対する $x \in A \iff f(x) \in B$ を含む計算可能な関数 $f \colon \mathbb{N} \to \mathbb{N}$ の合計です。存在する場合、$A$ は $B$ に *m 還元可能* で、$A \le_m B$ と書きます。
2. **1 対 1 削減** は、単射的な多対 1 削減です。存在する場合は、$A \le_1 B$ と書き込みます。
:::

::: lean def:rice-many-one
:::

many-one という言葉は、$f$ が 1 人に多くの質問を送信する可能性があることを意味します。 1 対 1 のリダクションは多対 1 のリダクションを意味するため、$A \le_1 B$ は $A \le_m B$ を意味します。 @fig:rice-reduction は 2 つのボックスとしてリダクションを描画します。マップ $f$ が最初に配置され、その後に $B$ のディサイダーが配置されます。単語のセットまたはペアは、そのコードを通じて同じ方法で削減されます。

::: figure fig:rice-reduction {fig=f5-rice-reduction width=0.9}
$A$ から $B$ への多対 1 の縮小 $f$。左側では、$f$ は $A$ を $B$ に送信し、$\mathbb{N}$ の残りを残りに送信します。そうです、$f$ から構築された $A$ のディサイダーと $B$ のディサイダーです。$f(x)$ の答えは $x$ の答えです。
:::

::: proposition prop:rice-transitive (削減の構成要素)
すべてのセット $A$、$B$、および $C$:

1. $A \le_m A$、$A \le_m B$ と $B \le_m C$ の場合は $A \le_m C$。
2. $A \le_m B$ は、$\mathbb{N} \setminus A \le_m \mathbb{N} \setminus B$ の場合に正確に当てはまります。

$\le_1$についても同様です。
:::

::: proof
1. ID は $A$ を $A$ に短縮します。 $f$ が $A$ を $B$ に削減し、$g$ が $B$ を $C$ に削減する場合、$g \circ f$ は合計で計算可能であり、$x \in A \iff f(x) \in B \iff g(f(x)) \in C$ になります。 $f$ と $g$ の場合、恒等式と $g \circ f$ は単射的です。
2. $x \in A \iff f(x) \in B$ は $x \notin A \iff f(x) \notin B$ と同じであるため、同じ $f$ が機能します。
:::

::: lean prop:rice-transitive
:::

::: proposition prop:rice-down (決断力が下がる)
$A \le_m B$ にしましょう。 $B$ が決定可能であれば、$A$ も決定可能です。したがって、$A$ が決定不可能な場合は、$B$ も決定不可能です。
:::

::: proof
$f$ を $A$ から $B$ に縮小します。次に、計算可能な関数の合計 (@def:rgm-decidable) である $\chi_A = \chi_B \circ f$ です。
:::

::: lean prop:rice-down
:::

@prop:rice-down の 2 番目の文は、この章の残りの部分でリダクションがどのように使用されているかを示しています。 $B$ が決定不可能であることを証明するには、既知の決定不可能なセット (ほとんどの場合 $K$) を $B$ に * します。方向性が重要です。 $B$ を $K$ に縮小すると、$B$ は $K$ よりも難しくなく、すべての決定可能なセットに 1 つ (@exr:rice-decidable-reduces) があることがわかります。

## $K$ および $K_0$

写像 $e \mapsto \pi(e, e)$ は単射なので、@prop:halt-pairs の証明により $K \le_1 K_0$ が得られます。 s-m-n 定理により、2 つの集合は反対方向にも減少します。

::: proposition prop:rice-k-k0 ($K$ と $K_0$ は同等です)
$K \le_1 K_0$と$K_0 \le_1 K$。
:::

::: proof
最初のものは上に示されています。 2 番目の場合、$P_c$ を、$(z, y)$ で $y$ を無視し、$z = \pi(e, x)$ で $e$ と $x$ を計算し、$\Phi(e, x)$ を実行する 2 つの入力のプログラムとします。 @thm:halt-universalと@thm:rgm-pairing-computableによるプログラムです。 $f(z) = s^1_1(c, z)$にしましょう。すべての入力 $y$、$y$ 上の $P_{f(z)}$ は、$(z, y)$ 上の $P_c$ と同じことを行います。それで
$$ f(z) \in K \iff \varphi_{f(z)}(f(z)) \downarrow \iff \Phi(e, x) \downarrow \iff z \in K_0. $$
関数 $f$ は、@thm:halt-smn によって原始帰納的であり、@exr:halt-smn-length によって単射的です。
:::

::: lean prop:rice-k-k0
:::

証明は、この章で繰り返されるパターンを示しています。 $K$ から集合 $B$ について質問するには、$e$ から、$P_e$ が $e$ で停止するかどうかに依存するプログラムを構築し、s-m-n 定理でその数を計算させます。プログラム $P_{f(z)}$ には独自の入力は必要なく、プログラムが停止するかどうかという事実のみが答えを伝えます。

Mathlib は、コーディングを使用して任意の型のセットの両方の関係を、`≤₀` および `≤₁` という表記を持つ `ManyOneReducible` および `OneOneReducible` として定義します。補題 `ManyOneReducible.trans`、`manyOneReducible_refl`、および `OneOneReducible.to_many_one` は @prop:rice-transitive の一部であり、`ComputablePred.computable_of_manyOneReducible` は @prop:rice-down です。

::: check chk:rice-reductions
1. 偶数の集合は集合 $\{ 0 \}$ に m 縮約可能ですか? $\{ 0 \}$ は $\emptyset$ に m-還元可能ですか?
2. $A \le_m B$ とし、$B$ を有限とします。 $A$ は有限でなければなりませんか?
3. マップ $e \mapsto \pi(e, e)$ が多対 1 の縮小だけでなく、1 対 1 の縮小であるのはなぜですか?
:::
