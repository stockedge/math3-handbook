---
title: 「還元性候補」
---

候補は、Tait の証明で使用される 3 つの特性を持つ項のセットです。このセクションでは、候補を定義し、それらが型に必要な 2 つの構造の下で閉じられていることを証明し、最小の 1 つを見つけます。

## 中立的な用語と候補者

::: definition def:girsn-neutral (中立項)
**中立用語** は、抽象化ではない用語、つまり、@def:stlc-reducible のような変数またはアプリケーションです。
:::

::: lean def:girsn-neutral
:::

中立的な用語 $M$ は、引数の前に置かれても新しい redex を作成しません。$M N$ の redex は、$M$ と $N$ の redex です。これが、@prop:stlc-reducible-sn の証明のように、以下の条件 CR3 の理由です。

::: definition def:girsn-candidate (還元可能性候補)
**還元可能候補**は、3 つのプロパティを持つ項のセット $R$ です。

1. (CR1) $R \subseteq \mathrm{SN}$。
2. (CR2) $M \in R$ と $M \to_\beta M'$ の場合は、$M' \in R$。
3. (CR3) $M$ がニュートラルで、$M \to_\beta M'$ を持つすべての $M'$ が $R$ にある場合は、$M \in R$。

すべての候補のセットを $\mathcal{C}$ と書きます。
:::

::: lean def:girsn-candidate
:::

標準形式の中立項にはリダクションがないため、CR3 はそれをすべての候補に入れます。特に、すべての候補にはすべての変数が含まれるため、空ではありません。

CR3も下から候補を埋めます。中立項が SN にあり、それが到達するすべての項が中立であるとします。次に、CR3 は通常の項を最初に配置し、次にリダクトがすでに入力されている各項を $\nu$ (@fig:girsn-conditions) の順序で配置します。 CR3 はそれについて何も述べていないため、抽象化によってこれが阻止されます。

::: figure fig:girsn-conditions {fig=f7-girsn-conditions width=1.0}
2 つの削減グラフの CR3。左、$(\lambda x.x\,y)\,((\lambda z.z)\,w)$ が到達する 4 つの項はすべて中立です。数値は、CR3 がすべての候補にそれらを配置する順序を示します。最初は削減のない $w\,y$、次に $\nu = 1$ を含む 2 つの用語 (いずれかの順序)、次に $\nu = 2$ を含む最上位の用語です。そうです、$(\lambda x.x)\,(\lambda y.y)$ の唯一の縮小は抽象化 $\lambda y.y$ であるため、CR3 はどちらの項もすべての候補に強制法的に入れません。
:::

::: proposition prop:girsn-sn-candidate (SNが候補です)
集合 SN は候補であり、すべての候補が含まれます。
:::

::: proof
CR1 は定義上成立します。 CR2 の場合、$M'$ を無限に縮小すると、前にステップ $M \to_\beta M'$ を付けた $M$ の 1 つが得られます。 CR3 の場合、$M$ の無限縮小は、ある $M'$ へのステップから始まり、$M'$ の無限縮小として続きます。そのようなすべての $M'$ が SN にある場合、何も存在しません。すべての候補は CR1 による SN のサブセットです。
:::

::: lean prop:girsn-sn-candidate
:::

## 矢印と交差点

項のセット $R$ および $S$ については、次のようにします。
$$ R \to S = \{ M \mid M N \in S \text{ for every } N \in R \}. $$
候補 $R$ および $S$ の場合、これは Tait のメソッドが矢印タイプに与えるセットで、$\mathrm{Red}_A$ および $\mathrm{Red}_B$ の代わりに $R$ および $S$ が使用されます。

::: proposition prop:girsn-arrow (候補者の矢印)
$R$ と $S$ が候補である場合は、$R \to S$ も候補です。
:::

::: proof
タイプ $A \to B$ の @prop:stlc-reducible-sn の証明では、$\mathrm{Red}_A$ および $\mathrm{Red}_B$ の CR1 ～ CR3 のみが使用されます。 $R$ と $S$ でこれを繰り返します。 CR1の場合は$M \in R \to S$とします。変数 $x$ は $R$ 内にあるため、$M x \in S \subseteq \mathrm{SN}$ となり、$M$ を無限に縮小すると、$M x$ の 1 つが得られます。 CR2 の場合、$M \in R \to S$ と $M \to_\beta M'$ の場合、$N \in R$ には $M N \in S$ と $M N \to_\beta M' N$ があるため、$S$ の CR2 による $M' N \in S$ になります。 CR3 の場合、$M$ を $R \to S$ のすべての 1 ステップ削減でニュートラルにし、$N \in R$ にします。 $R$ の CR1 によって存在する $\nu(N)$ に対する帰納法によって $M N \in S$ を証明します。 $M N$ という用語はニュートラルであるため、$S$ の CR3 によって、$M N$ の各 1 ステップの削減が $S$ に収まれば十分です。 $M$ は抽象化ではなく、$M N$ はリデックスではないため、$M N$ のステップは $M$ または $N$ のステップになります。 $M' N$ へのステップには $M' \in R \to S$ があるため、$M' N \in S$ になります。 $M N'$ へのステップには、$R$ と $\nu(N') < \nu(N)$ の CR2 による $N' \in R$ があるため、帰納法仮説による $M N' \in S$ になります。
:::

::: lean prop:girsn-arrow
:::

::: proposition prop:girsn-forall (候補者の交差点)
1. 空ではない候補の集合の共通部分が候補です。
2. $\mathrm{N}_0$ を $M \in \mathrm{SN}$ の項の集合とし、$M$ の縮小が抽象化で終わらないようにします。すると、$\mathrm{N}_0$が候補となり、すべての候補に含まれます。したがって、$\mathrm{N}_0$ はすべての候補の交差点です。
:::

::: proof
1. 少なくとも 1 つのインデックス $i_0$ を持つ $R = \bigcap_i R_i$ とします。次に$R \subseteq R_{i_0} \subseteq \mathrm{SN}$。 $M \in R$ と $M \to_\beta M'$ の場合、$R_i$ の CR2 により、各 $i$ の $M' \in R_i$。 $M$ がニュートラルで、そのリダクトが $R$ にある場合、それらは各 $R_i$ にあるため、各 $i$ の $R_i$ の CR3 による $M \in R_i$ になります。
2. CR1 は定義上成立します。 CR2 の場合、$M$ の削減 $M'$ の削減は、$M$ の削減の一部です。 CR3 の場合、$\mathrm{N}_0$ のすべての 1 ステップ削減で $M$ をニュートラルにします。次に、@prop:girsn-sn-candidate のように $M \in \mathrm{SN}$ となります。 $M$ のリダクションは空でニュートラル $M$ で終わるか、リダクションへのステップから始まり抽象化で終わらないかのいずれかです。つまり$M \in \mathrm{N}_0$。ここでは、$R$ を候補とします。 $\nu(M)$ の帰納法により、各 $M \in \mathrm{N}_0$ が $R$ 内にあることを示します。空のリダクションは $M$ で終わるため、$M$ という用語は中立です。その 1 ステップ削減は、CR2 による $\mathrm{N}_0$ であり、より小さい $\nu$ であるため、帰納法仮説によると $R$ となり、$R$ の CR3 による $M \in R$ になります。
:::

::: lean prop:girsn-forall
:::

したがって、包含順に並べられた候補は、最小の候補 $\mathrm{N}_0$ と最大の候補 SN (@fig:girsn-lattice) の間に位置します。候補の各ファミリーには最大の下限、その交差、または空のファミリーの SN があります。すべてのファミリーには、そのすべてのメンバーを含む候補の共通部分である最小上限も存在するため、$\mathcal{C}$ は完全な格子になります。 @exr:girsn-reach では、両端の間に多くの候補が表示されます。

::: figure fig:girsn-lattice {fig=f7-girsn-lattice width=1.0}
$\mathrm{N}_0$とSNの間の候補。内部セット $\mathrm{N}_0$ は、抽象化に到達しない SN 内の変数 $x\,(\lambda y.y)$ および $(\lambda y.y)\,x$ を保持します。 @prop:girsn-arrow の候補 $\mathrm{N}_0 \to \mathrm{N}_0$ は、$\lambda y.y$ と $\lambda x.x\,x$ を追加し、$\mathrm{N}_0$ の各項を $\mathrm{N}_0$ の項に送信します。候補 SN はすべての強力な正規化項を保持しており、その中には $\lambda x.\lambda y.y$ があり、$x$ を $\lambda y.y$ に送信します。 $\Omega$ という用語は候補にありません。
:::

## 条件のテスト

候補は無限集合であるため、プログラムはそれをテストできません。 1 ステップ削減で閉じられた SN の項の有限集合 $U$ で条件をテストできます。 $R$ が候補の場合、$U$ の項のリダクションが $U$ にあるため、$R \cap U$ は $U$ 内の CR2 および CR3 のテストに合格します。関数 `Close` は、各用語の $\nu$ を使用して、用語のリストからそのような $U$ を構築します。 `Check` はサブセットをテストし、`Least` は CR3 によって $\nu$ の順序で $\mathrm{N}_0 \cap U$ を計算します。

```go file=examples/F7/girsn/cand.go region=girsn-neutral
// Neutral tells whether m is neutral: a variable or an application, and not
// an abstraction. Put in front of an argument, a neutral term makes no redex.
func Neutral(m *ulc.Term) bool { return m.Kind != ulc.Lam }

// Universe is a finite set of strongly normalizing terms that is closed under
// one-step reduction: Next[i] lists the reducts of Terms[i], and Nu[i] is ν.
type Universe struct {
    Terms []*ulc.Term
    Next  [][]int
    Nu    []int
}

// Check tests CR2 and CR3 for the subset r of u, where r[i] says whether
// Terms[i] is in it. CR1 holds since every term of u is strongly normalizing.
// It gives "" when r passes, or the first failure.
func (u *Universe) Check(r []bool) string {
    for i, m := range u.Terms {
        all := true
        for _, j := range u.Next[i] {
            if r[i] && !r[j] {
                return fmt.Sprintf("CR2 fails: %s is in, its reduct %s is not", ulc.Show(m), ulc.Show(u.Terms[j]))
            }
            all = all && r[j]
        }
        if !r[i] && Neutral(m) && all {
            return fmt.Sprintf("CR3 fails: %s is neutral, its reducts are in, it is not", ulc.Show(m))
        }
    }
    return ""
}

// Least gives the least subset of u that satisfies CR3: a term is in it when
// it is neutral and all its reducts are in it. The reducts of a term have a
// smaller ν, so the terms are decided in the order of ν.
func (u *Universe) Least() []bool {
    r := make([]bool, len(u.Terms))
    for v := 0; ; v++ {
        more := false
        for i, m := range u.Terms {
            if u.Nu[i] != v {
                more = more || u.Nu[i] > v
                continue
            }
            r[i] = Neutral(m)
            for _, j := range u.Next[i] {
                r[i] = r[i] && r[j]
            }
        }
        if !more {
            return r
        }
    }
}
```

`ExampleUniverse` は、5 つの項が到達する項を $U$ に取ります。それらすべてのセットが合格します。 CR3 が強制法的に組み込む最初の項で正規項のセットは失敗し、最小のセットには抽象化に達しない中立項が保持されます。

```text
U: (λx.x)y, (λx.x)(λy.y), (λx.xx)(λy.y), x(λy.y), λx.(λy.y)x, y, λy.y
all of U: passes
normal terms: CR3 fails: (λx.x)y is neutral, its reducts are in, it is not
least: (λx.x)y, x(λy.y), y
least set: passes
```

::: check chk:girsn-candidates
1. $(\lambda x.x)\,y$ と $(\lambda x.x)\,(\lambda y.y)$ のどちらが $\mathrm{N}_0$ に含まれますか?
2. すべての候補に $x\,y$ が含まれるのはなぜですか?
3. SN の中立項のセットが候補ではないのはなぜですか?
:::
