---
title: 演習
---

::: exercise exr:cstr-one-element {level=1}
$V_3$ のサブセット $\{1, \{1\}\}$ を選択するパラメーターなしの数式を見つけます。計算式のない@fig:cstr-openingの並びです。この 2 つのセットの共通点は何ですか?
:::

::: exercise exr:cstr-l-five {level=1}
$L_5$ に 65536 個の要素があることを示します。そのうち、$L_4$ にないものは何個ありますか?
:::

::: exercise exr:cstr-omega-singleton {level=1}
$\{\omega\} \in L_\beta$ で最小の $\beta$ を見つけます。
:::

::: exercise exr:cstr-finite-subsets {level=1}
$L_\alpha$ の各有限サブセットが $L_{\alpha + 1}$ の要素であることを示します。 $\lambda$ を極限順序数とします。 $L_\lambda$ の各有限サブセットが $L_\lambda$ の要素であることを示します。
:::

::: exercise exr:cstr-stage-element {level=2}
1. $L_\alpha \in L_{\alpha + 1}$ と $L_\alpha \notin L_\alpha$ 、および $L_\alpha$ のランクが $\alpha$ であることを示します。
2. $\alpha$ を無限大とし、$b \in L_\alpha$ とします。 $L_\alpha \setminus \{b\}$ が $L_{\alpha + 1}$ にあり、$L_\alpha$ にないことを示します。ステージ $\alpha + 1$ には新しいセットが何セット追加されますか?
:::

::: exercise exr:cstr-rank {level=2}
1. 集合 $x \in \mathbf{L}$ のランクが最大でもその構築順序であることを示します。
2. 2 つの数値が異なる集合を見つけます。
3. $\mathbf{V} = \mathbf{L}$ だとします。可算的な $\gamma$ ごとに、$\gamma$ よりも大きい構築順序を持つランク $\omega$ のセットが存在することを示します。
:::

::: exercise exr:cstr-h-omega-one {level=2}
証明: $\mathbf{V} = \mathbf{L}$ の場合、$L_{\omega_1} = H(\omega_1)$。セット $x \in H(\omega_1)$ の場合、$x$ を含み、$\sigma$ が true であるステージ $L_\delta$ と、$x$ と $\operatorname{TC}(x)$ のすべての要素を含む可算 $X \preccurlyeq L_\delta$ を取得します。その後、$X$を崩壊させます。
:::

::: exercise exr:cstr-l-of-a-cap {level=2}
$A$ をセットとし、$B = A \cap \mathbf{L}[A]$ とします。 @thm:cstr-l-of-a を使用せずに、各 $\alpha$ について $L_\alpha[A] = L_\alpha[B]$ であることを帰納法で証明します。次に、$A = \{x\}$ の $\mathbf{L}[A]$ を見つけます ($x \notin \mathbf{L}$)。
:::

::: exercise exr:cstr-l-singleton {level=2}
$x \subseteq \omega$ にしましょう。 $\mathbf{L}(\{x\}) = \mathbf{L}[x]$ を表示します。選択公理は $\mathbf{L}(\{x\})$ に当てはまりますか?
:::

::: exercise exr:cstr-v-l-hod {level=2}
$\mathbf{V} = \mathbf{L}$ が $\mathbf{HOD} = \mathbf{V}$ を意味することを示します。 @thm:cstr-minimal で証明を 1 つ与えてください。 $\alpha$ の帰納法によって、$L_\alpha$ の各要素が順序定義可能であることを示す 2 つ目のものを与えます。
:::

::: exercise exr:cstr-v-omega {level=2}
1. $V_\omega = L_\omega$ と $V_{\omega + 1} \ne L_{\omega + 1}$ を表示します。違いの要素を挙げていただけますか?
2. ある $\alpha > \omega$ に対して $V_\alpha = L_\alpha$ があるとします。 $|\alpha| \ge 2^{\aleph_0}$ を表示します。
3. $\mathbf{V} = \mathbf{L}$ だとします。各 $\gamma$ に対して、$V_\alpha = L_\alpha$ を含む $\alpha > \gamma$ があることを示します。
:::

::: exercise exr:cstr-new-reals {level=2}
私たちはZFCで働いています。 $Z$ を、$L_{\alpha + 1} \setminus L_\alpha$ に $\omega$ のサブセットが含まれる可算順序数 $\alpha$ のセットとする。

1. $Z$ の 2 つの要素を見つけます。
2. $\omega_1^{\mathbf{L}} = \omega_1$ だとします。 $Z$ が不可算であることを示します。 $\mathbf{L}$ では @exr:cstr-h-omega-one を、$\mathbf{L}$ ではカントールの定理を使用します。
:::

::: exercise exr:cstr-quantifiers {level=2 compute=true}
$V_3$ の 16 個のサブセットのそれぞれについて、定義するパラメーターを持たない式内の量化子の最小数を見つけます。量化子を必要としないサブセット、1、2 はいくつありますか?
:::

::: exercise exr:cstr-lean {level=2 lean=true}
Mathlib では、`A.Definable₁ L s` は、セット `s` がセット `A` のパラメーターを使用して言語 `L` の構造体で定義できることを示します。 @prop:cstr-def-finite のように、有限構造の各サブセットがパラメーターで定義可能であることをLeanで証明します。
:::

::: exercise exr:cstr-inner-model-test {level=3}
各セット $x \subseteq N$ がいくつかの $y \in N$ のサブセットである場合、クラス $N$ を *ほぼユニバーサル* と呼びます。私たちはZFで働いています。 $N$ をすべての順序数を含む推移的クラスとしましょう。

1. $N$ がほぼ普遍的であり、各分離公理が $N$ で真であると仮定します。 $N$ が内部モデルであることを示します。
2. 各内部モデルがほぼ普遍的であることを示します。
:::

::: exercise exr:cstr-dc {level=3}
依存選択の公理 (@def:cho-dependent-choice) が $\mathbf{V}$ で真であると仮定します。 $\mathbf{L}(\mathbb{R})$、$\mathbb{R} = \mathcal{P}(\omega)$ ではそれが真であることを示します。

1. $\mathbf{L}(\mathbb{R})$ で定義可能な $\mathbf{Ord} \times \mathbb{R}$ から $\mathbf{L}(\mathbb{R})$ へのクラス関数 $F$ を見つけます。セクション 2.8 と同様に $\mathbf{L}(\mathbb{R})$ の要素に名前を付けますが、パラメータとして 1 つの実数を許可します。
2. $X \ne \emptyset$ と $R \subseteq X \times X$ が $\mathbf{L}(\mathbb{R})$ にあり、各 $x \in X$ に $x \mathrel{R} y$ を含む $y \in X$ があると仮定します。 $\mathbf{V}$ の依存選択を使用して、シーケンス $x_0 \mathrel{R} x_1 \mathrel{R} x_2 \cdots$ につながる実数 $r_0, r_1, \dots$ のシーケンスを見つけます。実数を 1 つの実数にコーディングします。
:::

::: exercise exr:cstr-goedel-operations {level=3}
ゲーデルは $\mathbf{L}$ も数式のコードなしで定義しました。タプルを Z​​XQ1QXZ とし、$(x_1) = x_1$ とします。操作 $\{X, Y\}$、$X \setminus Y$、$X \times Y$、$\operatorname{dom}(X) = \{u : \exists v\ (u, v) \in X\}$、および
$$ \begin{aligned} E(X) &= \{(u, v) \in X : u \in v\}, & X^{-1} &= \{(v, u) : (u, v) \in X\}, \\ Q(X) &= \{((u, v), w) : ((u, w), v) \in X\}, & R(X) &= \{((u, v), w) : (u, (v, w)) \in X\} . \end{aligned} $$

1. $A = \{0, 1, 2\}$ の $E(A \times A)$ を検索します。
2. $i \ne j$ と $i, j \le n$ とします。これらの演算の有限多数により、$\{(x_1, \dots, x_n) \in A^n : x_i \in x_j\}$ が $A$ から得られることを示します。
3. $A$ を推移的とします。各式 $\varphi$ について、これらの演算により $A$ から $\{(x_1, \dots, x_n) \in A^n : (A, \in) \models \varphi[x_1, \dots, x_n]\}$ が得られることを示します。
4. これら 8 つの演算により、$\operatorname{Def}(A)$ の各要素は $A$ と $A$ の有限個の要素から得られると結論付けます。
:::

::: exercise exr:cstr-hod-hod {level=4 source=mcaloon1974}
$\mathbf{V} = \mathbf{HOD}$ という文は、モデル $\mathbf{HOD}$ では真である必要はありません。マカルーンは、$\mathbf{HOD}$ を何度も作成した場合に得られるモデルのシーケンスを研究しました。

1. $\mathbf{L}$ の代わりに $\mathbf{HOD}$ を使用して、@thm:cstr-minimal のパート 1 の証明に従います。どの段階で壊れますか？
2. ZF で $\mathbf{L} \subseteq \mathbf{HOD}^{\mathbf{HOD}} \subseteq \mathbf{HOD}$ を示します。ここで、$\mathbf{HOD}^{\mathbf{HOD}}$ は、$\mathbf{HOD}$ が遺伝的に順序定義可能と呼ぶ集合のクラスです。
3. $\mathbf{HOD} = \mathbf{L}$ だとします。 $\mathbf{V} = \mathbf{HOD}$ は $\mathbf{HOD}$ において真ですか?
:::

## それについて話してください

- 数式で $V_4$ の各サブセットに名前を付けることができるのに、$V_\omega$ の各サブセットに名前を付けることができない理由を友人に説明してください。
- ゲーデルの $\mathbf{L}$ には、存在する必要があるセットのみが含まれています。 $\mathbf{V} = \mathbf{L}$ は数学全体にとって良い公理ですか?賛成の理由と反対の理由を 1 つ見つけてください。
- *教えてください* 内部モデル $N$ に住んでいて、そこで $\mathbf{L}$ の構築を行っている人を考えてみましょう。この人が私たちと同じクラス $\mathbf{L}$ を見つけた理由を説明してください。
- プロジェクト: $V_3$ の 16 のサブセットのポスターを、それぞれの式を含めて作成します。読者に短い式を尋ね、手動で、またはセクション 2.9 のプログラムを使用して確認してください。
