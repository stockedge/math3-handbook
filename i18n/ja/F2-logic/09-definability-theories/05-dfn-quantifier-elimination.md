---
title: 量指定子の削除
---

量化子のない式は理解するのが簡単です。その真実は、その自由変数に関する原子的な事実のみに依存します。一部の理論には、各式が量化子のない式と同等であるという特性があります。このセクションでは、アルゴリズムによって $\mathrm{DLO}$ について証明し、3 つの結果を導き出します。

## 定義

::: definition def:dfn-quantifier-elimination (量指定子の削除)
$\mathcal{L}$ の理論 $T$ は、各式 $\varphi(x_1, \dots, x_n)$ に対して次のような量化子のない式 $\psi(x_1, \dots, x_n)$ がある場合、**量化子の削除** を持ちます。
$$
T \models \forall x_1 \, \cdots \, \forall x_n \, (\varphi \leftrightarrow \psi) 。
$$
:::

文 $\varphi$ の場合、式 $\psi$ は量化子のない文です。 $\mathcal{L}$ に定数シンボルがない場合、その唯一のアトミック センテンスは $\bot$ であるため、$\psi$ は $\bot$ または $\neg \bot$ と同等です。次の補題は、量化子の除去を一度に 1 つの量化子に減らします。 *リテラル* は、原子式またはその否定です。

::: lemma lem:dfn-qe-one (量指定子は 1 つで十分です)
$T$ を理論としましょう。 $\exists y \, \psi$ を、$\psi$ がリテラルの結合である任意の式とします。 $\exists y \, \psi$ の式の中に、量化子を持たず、自由変数を含む式 $\chi$ が常に存在し、自由変数のすべての値が $T \models \exists y \, \psi \leftrightarrow \chi$ になるとします。次に、$T$ には数量詞の削除があります。
:::

::: proof
式 $\varphi$ の帰納法により。アトミック式には量化子がありません。 $\varphi$ および $\varphi'$ が量化子のない $\psi$ および $\psi'$ と同等である場合、$\neg \varphi$ および $(\varphi \circ \varphi')$ は $\neg \psi$ および $(\psi \circ \psi')$ と同等です。式 $\forall y \, \varphi$ は $\neg \exists y \, \neg \varphi$ と同等であるため、$\exists y \, \varphi$ を扱う必要があります。帰納法により、$\varphi$ は量化子のない式 $\psi$ と等価です。 $\psi$ の原子式を命題変数として読み取ります。 @thm:bool-normal-form により、$\psi$ はリテラルの接続詞の論理和 $\delta_1 \vee \dots \vee \delta_r$ に相当します。量化子 $\exists y$ は $\vee$ に分布するため、$\exists y \, \varphi$ は $\exists y \, \delta_1 \vee \dots \vee \exists y \, \delta_r$ と等価となり、仮説は各 $\exists y \, \delta_i$ に適用されます。
:::

## 密な線形次数

::: theorem thm:dfn-dlo-qe (DLO には数量詞の削除があります)
理論 $\mathrm{DLO}$ には量化子の削除があります。
:::

::: proof
@lem:dfn-qe-one の仮説を検証します。 $\psi$ を変数 $y, x_1, \dots, x_n$ 内のリテラルの結合とします。線形順序では、$\neg (u < v)$ は $(v < u \vee u = v)$ と同等、$\neg (u = v)$ は $(u < v \vee v < u)$ と同等です。これらの置換と分配法則の後、$\psi$ は元素式 $u < v$ と $u = v$ の論理積の論理和になります。ここでも、$\exists y$ は $\vee$ 上に分布するため、$\psi$ を原子式の論理積とみなすことができます。 $y$ のない結合は、$\exists y$ の範囲外に移動できます。次に:

- $y < y$ が結合の場合、$\exists y \, \psi$ は $\bot$ と同等になります。結合 $y = y$ は削除できます。
- $y = x_i$ または $x_i = y$ が結合の場合、$\exists y \, \psi$ は量化子を持たない $\psi[x_i / y]$ と同等になります。
- それ以外の場合、$\psi$ は、インデックスの 2 つのセット $I, J$ に対して $\bigwedge_{i \in I} x_i < y \wedge \bigwedge_{j \in J} y < x_j$ になります。

最後のケースでは、$\exists y \, \psi$ は $\mathrm{DLO}$ から $\bigwedge_{i \in I, \, j \in J} x_i < x_j$ までと同等であり、$I$ または $J$ が空の場合は $\neg \bot$ であると主張します。 $y$ が存在する場合、$x_i < y < x_j$ は推移性により $x_i < x_j$ を与えます。逆に、すべての $i \in I$ と $j \in J$ を $x_i < x_j$ とします。 $I$ と $J$ が両方とも空でない場合、$x_i$ を $i \in I$ を持つ $x_i$ の最大値とし、$x_j$ を $j \in J$ を持つ最小値とします。次に、$x_i < x_j$、密度はそれらの間の$y$を与えます。 $J$ が空の場合、最大の要素がないため、最大の $x_i$ の上に $y$ があります。 $I$ が空の場合、最小要素がないため、最小の $x_j$ の下に $y$ があります。両方が空の場合は、どの要素でも使用できます。
:::

@fig:dfn-qe-step は最後のケースを示しています。各ステップは式の有限な書き換えであるため、証明はアルゴリズムです。

::: figure fig:dfn-qe-step {fig=f2-dfn-qe-step width=0.95}
1 つの量化子が密な順序で削除されました: $\exists y \, (x_1 < y \wedge x_2 < y \wedge y < x_3 \wedge y < x_4)$。下限 $x_1, x_2$ はすべて上限 $x_3, x_4$ よりも下になければならず、密度によって最大の下限と最小の上限の間のギャップに点 $y$ が配置されます。したがって、この式は、$x_i < x_j$ と $i \in \{1, 2\}$ および $j \in \{3, 4\}$ の 4 つの条件と同等です。
:::

::: algorithm alg:dfn-dlo-qe (密な注文の量指定子の削除)
入力: $\{<\}$ の式 $\varphi$。出力: 量化子を持たず、$\varphi$ の変数の間に自由変数を含む式。$\mathrm{DLO}$ の各モデルの $\varphi$ に相当します。

1. $\varphi$ がアトミックまたは $\bot$ の場合は、$\varphi$ を返します。 $\varphi$ が $\neg \varphi_1$ または $(\varphi_1 \circ \varphi_2)$ の場合、アルゴリズムをパーツに適用します
2. $\varphi$ が $\forall y \, \varphi_1$ の場合、手順 3 を $\exists y \, \neg \varphi_1$ に適用し、結果の否定を返します。
3. $\varphi$ が $\exists y \, \varphi_1$ の場合、アルゴリズムを $\varphi_1$ に適用し、結果を元素式 $u < v$ と $u = v$ の論理積の論理和として書き込みます。
4. 各結合で: $y < y$ が発生した場合、結合を削除します。各 $y = y$ をドロップします。 $y = x$ または $x = y$ が $x \neq y$ とともに発生する場合は、どこにでも $y$ の代わりに $x$ を入力します。それ以外の場合は、各結合 $u < y$ および各結合 $y < w$ について、$y$ を含む結合を $u < w$ に置き換えます。
5. 接続詞の論理和を返します。何も残っていない場合は $\bot$ を返します。
:::

example/F2/efgame の関数 `Eliminate` がアルゴリズムを実行します。 1 つの接続詞のステップ 4 は次のようになります。

```go file=examples/F2/efgame/qe.go region=exists
var rest conj
var below, above []string // the y with y < x, and the z with x < z
for _, a := range c {
    switch {
    case a.U == x && a.V == x:
        if a.Less { // x < x is false
            return nil, false
        }
    case !a.Less && (a.U == x || a.V == x): // x = y: put y for x everywhere
        y := a.U
        if y == x {
            y = a.V
        }
        return substitute(c, x, y)
    case a.Less && a.V == x:
        below = append(below, a.U)
    case a.Less && a.U == x:
        above = append(above, a.V)
    default:
        rest = append(rest, a)
    }
}
// some x lies above each y and below each z exactly when each y lies below each z
for _, y := range below {
    for _, z := range above {
        rest = append(rest, atom{true, y, z})
    }
}
return clean(rest)
```

::: example ex:dfn-qe-run (2回のエリミネーション)
$\exists z \, (x < z \wedge z < y)$ の場合、結合には $z$ の下に $x$ があり、その上に $y$ があるため、ステップ 4 では $x < y$ が得られます。密な順序では、$x$ と $y$ の間の点は、$x < y$ のときに正確に存在します。

$\forall z \, (z < x \to z < y)$ の場合、ステップ 2 は $\exists z \, \neg (z < x \to z < y)$、つまり $\exists z \, (z < x \wedge \neg (z < y))$ になります。否定された原子は $y < z \vee y = z$ になるので、接続詞が 2 つあります。最初の $z < x \wedge y < z$ は $y < x$ を与えます。 2 番目の $z < x \wedge y = z$ は、$z$ に $y$ を代入して $y < x$ を与えます。出力は$\neg (y < x)$です。言葉で言えば、$x$ より下の各点は、まさに $x \leq y$ のときに $y$ よりも下になります。
:::

テストでは、文と最大 3 つの自由変数を含む数式の出力をチェックします。文の場合、出力には変数がなく、その真理値は $(\mathbb{Q}, <)$ の文の真理値です。式の場合、値 $0, 1, 2, 3$ を自由変数に割り当てるたびに、出力と入力は $(\mathbb{Q}, <)$ で一致します。これらの代入により自由変数の各次数が決まり、@thm:dfn-automorphism により、$(\mathbb{Q}, <)$ の式の真偽はその次数にのみ依存します。

## 3 つの結果

まず、量化子の除去により、アルゴリズムを使用して @prop:dfn-dlo-complete の 2 番目の証明が得られます。 $\{<\}$ の文 $\sigma$ は、$\mathrm{DLO}$ では、接続詞によって $\bot$ から構築される量化子のない文と同等です。したがって、$\bot$ または $\neg \bot$、および $\mathrm{DLO} \models \sigma$ または $\mathrm{DLO} \models \neg \sigma$ と同等です。 @alg:dfn-dlo-qe はどれを計算します。

次に、$\mathbb{Q}$ の定義可能なサブセットを見つけます。 $\mathbb{Q}$の*間隔*は、$\{ x : c < x < d \}$と$c, d \in \mathbb{Q} \cup \{-\infty, \infty\}$のセットです。

::: proposition prop:dfn-dlo-definable (論理的根拠の定義可能なサブセット)
$\mathbb{Q}$ のサブセットは、点と間隔の有限和集合である場合に限り、パラメーターを使用して $(\mathbb{Q}, <)$ で定義できます。
:::

::: proof
点 $c$ は $x = c$ によって定義され、区間は無限端の結合なしで $c < x \wedge x < d$ によって定義されます。したがって、点と区間の有限和集合が定義可能です。逆に、$\varphi(x, y_1, \dots, y_m)$ とパラメータ $b_1, \dots, b_m$ で $X$ を定義します。 @thm:dfn-dlo-qe と @prop:dfn-dlo-complete により、$\varphi$ は、$(\mathbb{Q}, <)$ では量化子のない式 $\psi$ と同等になります。その原子式は、$x$ といくつかの $b_j$、または 2 つのパラメーター、または $x$ とそれ自体を比較します。 @fig:dfn-intervals が示すように、パラメータは $c_1 < \dots < c_k$ の順序で配置され、$\mathbb{Q}$ を点 $c_i$ とそれらの間の間隔 $k + 1$ にカットします。これらの各部分では、$\psi$ の各原子式は一定の真理値を持っているため、$\psi$ も同様です。したがって、$X$ はいくつかの部分を結合したものです。
:::

::: figure fig:dfn-intervals {fig=f2-dfn-intervals width=0.95}
パラメータ $c_1 < c_2 < c_3$ は、$\mathbb{Q}$ を 3 つの点と 4 つの間隔に分割します。 $x$ に量化子のない式とこれらのパラメーターは、各部分で一定の真理値を持ちます。太く描画されたセットは、最初の区間、点 $c_2$、および最後の区間の和集合である $((x < c_1 \vee x = c_2) \vee c_3 < x)$ によって定義されます。
:::

第三に、この方法は他の理論にも適用できます。 $\mathcal{L}_P = \{0, S, +, <\} \cup \{ \equiv_m : m \geq 2 \}$ とします。ここで、$x \equiv_m y$ は、$m$ が $x$ と $y$ の差を割ることを意味します。これらの演算と関係を使用して $\mathfrak{P}$ を $\mathbb{N}$ とし、*プレスバーガー演算* を $\operatorname{Th}(\mathfrak{P})$ とします。 M. Presburger は、数量詞消去 [@presburger1929] があることを証明しました。私たちはこれを証拠なしで述べます。合同式が必要です。合同式がないと、$\exists y \, (x = y + y)$ には量化子のない同等の関数がありません。

$X \subseteq \mathbb{N}$ のセットは、$N$ と $p \geq 1$ が存在する場合、$x + p \in X$ の場合に限り、各 $x \geq N$、$x \in X$ に対して * ある時点から定期的* になります。

::: proposition prop:dfn-presburger-periodic (定義可能なプレスバーガー算術セット)
セット $X \subseteq \mathbb{N}$ は、ある時点から定期的である場合にのみ、パラメーターを使用して $(\mathbb{N}, +)$ で定義できます。
:::

::: proof
構造 $(\mathbb{N}, +)$ は、$x + x = x$ による $0$、$\exists z \, (\neg (z = 0) \wedge x + z = y)$ による順序、$0$ より上の最小要素としての数値 $1$、および $\exists z \, (x = y + m z \vee y = x + m z)$ による $x \equiv_m y$ を定義します。ここで、$m z$ は、$m$ 項 $z$ の合計です。したがって、$\mathfrak{P}$ と同じセットを定義します。 $\mathfrak{P}$ の量化子の削除により、$\varphi(x)$ でパラメータ付きで定義された集合 $X$ が量化子のない式で定義されます。その原子式では、$k x + c$ および $k' x + c'$ の 2 つの項と $k, k', c, c' \in \mathbb{N}$ を、$=$、$<$、または $\equiv_m$ によって比較します。 $=$ または $<$ による比較では、$x$ の係数が大きい側が勝つため、$x$ の真理値は $c + c'$ より大きくなります。 $\equiv_m$ による比較は、周期 $m$ と周期的です。 2 つのセットが $N$ と $N'$ で周期 $p$ と $p'$ で周期的である場合、それらの交差、和集合、補数は $\max(N, N')$ で周期 $p p'$ で周期的になります。したがって、$X$ はある時点から周期的になります。

逆に、$X$ を $N$ から周期 $p$ で周期的とします。次に、$X$ は、有限集合 $X \cap \{0, \dots, N + p - 1\}$ と、$N \leq r < N + p$ を持つ各 $r \in X$ の集合 $\{ x \geq N : x \equiv_p r \}$ の和集合になります。各数値は定義可能であるため、各部分も定義可能です。
:::

::: lean prop:dfn-presburger-periodic
:::

したがって、正方形のセットは $(\mathbb{N}, +)$ では定義できません。 $N$ を超えると、2 つの連続する正方形 $n^2$ と $(n + 1)^2$ の間のギャップは $2n + 1$ となり、無制限に増加するため、期間 $p$ は機能しません。乗算は加算から定義できません。第 10 章と第 11 章では、乗算を追加すると、定義可能なセットがさらに豊富になることが示されています。

::: check chk:dfn-qe
1. $\mathrm{DLO}$ の $\exists y \, (y < x \wedge y < z)$ から量化子を削除します。
2. $\operatorname{Th}(\mathbb{Z}, <)$ には $\{<\}$ の量化子の削除がありますか?ヒント: $(0, 1)$ と $(0, 2)$ のペアの $\exists z \, (x < z \wedge z < y)$ を見てください。
3. 偶数のセットは $(\mathbb{N}, +)$ で定義できますか?累乗のセットは$2$ですか?
:::
