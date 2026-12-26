---
title: クリプキモデル
---

用語を検索すると、$\vee$ のない式には証明がないことがわかります。 2 番目の方法は、すべての公式に機能し、真理値表の一部として直観主義的ロジックを実行します。直観主義的な証明のない公式は、新しい種類の有限モデルによって反駁されます。このセクションでは、それらを定義し、それらが直観主義的命題論理にとって健全かつ完全であることを証明し、対抗モデルを見つけるプログラムを提供します。

## 世界と強制法

世界を研究段階の知識の状態として考えてください。各段階でいくつかの原子的事実が確立され、研究は後の段階に進むことができ、そこでさらに多くのことが判明します。確立された事実は確立されたままですが、現在確立されていない事実は後で確立される可能性があり、異なる研究分野によって異なる事実が確立される可能性があります。

::: definition def:cuho-kripke (クリプキモデル)
**クリプキ モデル** $K = (W, \leq, V)$ は、半順序 $\leq$ と、各世界 $w$ に変数の集合 $V(w)$ を与えるマップ $V$ を持つ世界の空でない集合 $W$ であり、$w \leq v$ は $V(w) \subseteq V(v)$ を暗黙的に含みます。 $W$ が有限の場合、モデルは有限です。 $w \leq v$ の場合、$v$ は $w$ より上であると言います。
:::

::: lean def:cuho-kripke
:::

::: definition def:cuho-forcing (強制)
クリプキ モデルでは、関係 $w \Vdash A$ (「$w$ は $A$ を強制法する」と読みます) は、$A$ の帰納法によって定義されます。

1. $p \in V(w)$ および $w \Vdash \bot$ が決して成立しない場合は、$w \Vdash p$。
2. $w \Vdash A$ および $w \Vdash B$ の場合は $w \Vdash A \wedge B$。
3. $w \Vdash A$ または $w \Vdash B$ の場合は $w \Vdash A \vee B$。
4. $v \Vdash A$ を含むすべての $v \geq w$ の場合は $w \Vdash A \to B$、また $v \Vdash B$。

$w$ が $A$ を強制法しない場合は $w \nVdash A$ と書き、$w$ が $\Gamma$ の各式を強制法する場合は $w \Vdash \Gamma$ と書きます。
:::

::: lean def:cuho-forcing
:::

第 4 項だけが他の世界に目を向けています。これは知識の観点から BHK 条項を暗黙的に読み取ります。$A \to B$ は $w$ で確立され、その後の $A$ が確立される各段階で $B$ も確立されます。否定の場合、$w$ より上にワールドがない場合は $w \Vdash \neg A$ により $A$ が強制法されます。$A$ が確立できない場合は、$\neg A$ が確立されます。 1 つの世界を持つモデルは F2 の評価であり、その中で強制法することが真実です。

::: lemma lem:cuho-persistence (持続性)
$w \Vdash A$ と $w \leq v$ の場合は、$v \Vdash A$。
:::

::: proof
$A$ の誘導により。変数の場合、これは $V$ の条件であり、$\bot$ の場合は何も表示されません。 $\wedge$ および $\vee$ のケースは帰納仮説から導き出されます。 $w \Vdash A \to B$ と $w \leq v$ の場合、推移性により各 $u \geq v$ も $\geq w$ となるため、$A$ を強制法する各 $u \geq v$ は $B$ を強制法します。
:::

::: lean lem:cuho-persistence
:::

## 排除中道を否定するモデル

$V(w_0) = \emptyset$ と $V(w_1) = \{p\}$ の 2 つの世界 $w_0 \leq w_1$ を考えてみましょう。 $w_0$ では、$p$ という事実はまだ確立されていませんが、確立されるでしょう。次に、$w_0 \nVdash p$、$w_1 \Vdash p$以降は$w_0 \nVdash \neg p$です。つまり$w_0 \nVdash p \vee \neg p$。同じモデルでは、どちらの世界も $\neg p$ を強制法しないため、$w_0 \Vdash \neg\neg p$ になります。 $w_0 \nVdash p$、$w_0 \nVdash \neg\neg p \to p$以降。パースの法則の場合、$w_1 \Vdash p$、$w_1 \nVdash q$、および $w_1 \Vdash p$ 以降は $w_0 \nVdash p \to q$。したがって、どちらの世界でも $(p \to q) \to p$ が強制法され、$w_0$ は $p$ を強制法しません。 @fig:cuho-kripke は、このモデルを他の 2 人と一緒に描きます。

::: figure fig:cuho-kripke {fig=f7-cuho-kripke width=1.0}
3 つのクリプキ モデル、順番が上がって描かれています。それぞれの世界にはその変数が示されており、各モデルに基づく公式はその根幹で強制法されるものではありません。左: $w_0 \leq w_1$ と $w_1$ での $p$。これは、$p \vee \neg p$、$\neg\neg p \to p$、およびパースの法則を否定します。中央: ルート $w_0$ とその上に 2 つの世界があり、一方には $p$、もう一方には何も存在せず、$\neg p \vee \neg\neg p$ を否定します。ルートは、左側の世界のために $\neg p$ を強制法することも、右側の世界のために $\neg\neg p$ を強制法することもありません。右: 上の 1 つの世界に $p$ と $q$ があり、もう 1 つの世界に $p$ と $r$ があるルート。これは $(p \to q \vee r) \to (p \to q) \vee (p \to r)$ を否定します。
:::

## 健全性

::: proposition prop:cuho-kripke-sound (健全性)
$\Gamma \vdash_{\mathrm{i}} A$ の場合、すべてのクリプキ モデルですべてのワールドの $w$ と $w \Vdash \Gamma$ は $A$ を強制法します。特に、あるモデルのワールドが $A$ を強制法しない場合は、$\nvdash_{\mathrm{i}} A$ になります。
:::

::: proof
すべての $\Gamma$ および $w$ に対して、公開仮定が $\Gamma$ にある $A$ の直観的導出の帰納法によって。 $\Gamma$ には仮定があるため、$w$ はそれを強制法します。 $\wedge$ および ${\vee}\mathrm{I}$ のルールは、条項 2 および条項 3 に従います。 ${\to}\mathrm{E}$、$w \Vdash B \to A$、および $w \Vdash B$ の場合、条項 4 に $v = w$ が含まれる $w \Vdash A$ が与えられます。 ${\to}\mathrm{I}$ については、結論が $A = B \to C$ となり、$C$ の導出には未解決の仮定が含まれます。 $\Gamma \cup \{B\}$; $v \geq w$を$v \Vdash B$にしましょう。永続性 $v \Vdash \Gamma$ により、$v$ での帰納仮説は $v \Vdash C$ となり、$w \Vdash B \to C$ になります。 ${\vee}\mathrm{E}$ の場合、$w \Vdash B \vee C$ は $w \Vdash B$ または $w \Vdash C$ を与え、$\Gamma \cup \{B\}$ または $\Gamma \cup \{C\}$ を使用した一致分岐導出の帰納仮説は $w \Vdash A$ を与えます。 ${\bot}\mathrm{E}$ の場合、前提条件により $w \Vdash \bot$ が得られますが、これは決して成り立たないため、このケースは発生しません。
:::

::: lean prop:cuho-kripke-sound
:::

RAA ルールは Kripke モデルにとって適切ではありません。上記のモデルは、$w_0$ で $\neg\neg p$ を強制法しますが、$p$ は強制法しません。したがって、必然的に、証明は RAA で壊れます。

## 対抗モデルの探求

プログラムはすべての小さなモデルを試します。命令はルート $w_0$ を持つツリーになります。これは @exr:cuho-unravel で十分ですが、上向きに閉じられた各変数のワールドのセットによって与えられる $V$ が必要です。

::: algorithm alg:cuho-kripke (Search for a countermodel) {lean="none: the algorithm lists all tree models with at most m worlds, and this enumeration is long to write in Lean"}
入力: 式 $A$ と数値 $m$。出力: 順序が最大 $m$ 世界を持つツリーであり、ルートが $A$ を強制法しない、可能な限り少ない世界、または何も存在しないという答えを持つクリプキ モデル。

1. $n = 1, 2, \dots, m$の場合:
2. $w_0, \dots, w_{n-1}$ のワールド上の各ツリーについて、$i \geq 1$ を含む各 $w_i$ の $j < i$ を含む親 $w_j$ によって指定されます。
3. $A$ の各変数に対して上向きに閉じられた世界のセットの各選択について、$V(w)$ をそのセットに $w$ が含まれる変数のセットとする。 $w_0 \nVdash A$ の場合は、モデルを返します。
4. モデルが無い旨を返信します。
:::

```go file=examples/F7/cuho/kripke.go region=cuho-forces
// Forces reports whether the world w forces a: a variable by Val, never ⊥, A ∧ B and A ∨ B part by part at w, and
// A → B when every world v ≥ w that forces A forces B.
func (k *Model) Forces(w int, a *Prop) bool {
    switch a.Kind {
    case Atom:
        return k.Val[w][a.Name]
    case Bot:
        return false
    case And:
        return k.Forces(w, a.A) && k.Forces(w, a.B)
    case Or:
        return k.Forces(w, a.A) || k.Forces(w, a.B)
    }
    for v := w; v < k.N; v++ {
        if k.Le[w][v] && k.Forces(v, a.A) && !k.Forces(v, a.B) {
            return false
        }
    }
    return true
}
```

```go file=examples/F7/cuho/kripke.go region=cuho-kripke
// Countermodel searches the Kripke models whose order is a tree with at most max worlds, fewest worlds first, for
// one whose root does not force a. It gives nil if there is none of that size.
func Countermodel(a *Prop, max int) *Model {
    atoms := Atoms(a)
    for n := 1; n <= max; n++ {
        parent := make([]int, n)
        var found *Model
        var trees func(w int) bool
        trees = func(w int) bool {
            if w == n {
                k := &Model{N: n, Le: tree(parent)}
                found = valuations(k, atoms, a)
                return found != nil
            }
            for p := 0; p < w; p++ {
                parent[w] = p
                if trees(w + 1) {
                    return true
                }
            }
            return false
        }
        if trees(1) {
            return found
        }
    }
    return nil
}

// valuations tries each choice of an up-closed set of worlds for each variable.
func valuations(k *Model, atoms []string, a *Prop) *Model {
    var ups []int
    for s := 0; s < 1<<k.N; s++ {
        up := true
        for w := 0; w < k.N && up; w++ {
            for v := 0; v < k.N; v++ {
                if s>>w&1 == 1 && k.Le[w][v] && s>>v&1 == 0 {
                    up = false
                }
            }
        }
        if up {
            ups = append(ups, s)
        }
    }
    choice := make([]int, len(atoms))
    var try func(i int) bool
    try = func(i int) bool {
        if i == len(atoms) {
            k.Val = make([]map[string]bool, k.N)
            for w := 0; w < k.N; w++ {
                k.Val[w] = map[string]bool{}
                for j, x := range atoms {
                    if choice[j]>>w&1 == 1 {
                        k.Val[w][x] = true
                    }
                }
            }
            return !k.Forces(0, a)
        }
        for _, s := range ups {
            choice[i] = s
            if try(i + 1) {
                return true
            }
        }
        return false
    }
    if try(0) {
        return k
    }
    return nil
}
```

モデルは、各世界をその直下の世界とその変数とともに出力します。 `ExampleCountermodel` は、パースの法則、$\neg p \vee \neg\neg p$、および $(p \to q \vee r) \to (p \to q) \vee (p \to r)$ の @fig:cuho-kripke の 3 つのモデルを提供します。

```text
w0 {}; w1 > w0 {p}
w0 {}; w1 > w0 {p}; w2 > w0 {}
w0 {}; w1 > w0 {p q}; w2 > w0 {p r}
```

## 完全性

::: theorem thm:cuho-kripke-complete (有限クリプキモデルの完全性)
$\nvdash_{\mathrm{i}} A$ の場合、ある有限クリプキ モデルには $A$ を強制法しない世界があります。モデルには最大で $2^{s}$ ワールドがあると見なされます。ここで、$s$ は $\operatorname{Sub}(A)$ 内の式の数です。
:::

::: lean thm:cuho-kripke-complete
:::

証明では、$S = \operatorname{Sub}(A)$ の公式から 1 つのモデルを構築します。直感的な導出には弱化とカットが使用されます。$\Gamma \vdash_{\mathrm{i}} B$ と $\Gamma \subseteq \Delta$ の場合は $\Delta \vdash_{\mathrm{i}} B$、$\Gamma \vdash_{\mathrm{i}} B$ と $\Gamma \cup \{B\} \vdash_{\mathrm{i}} C$ の場合は $\Gamma \vdash_{\mathrm{i}} C$ です。 F2 の @prop:pnd-weakening と @prop:pnd-cut の証明は RAA を使用しないため、$\vdash_{\mathrm{i}}$ にも当てはまります。

集合 $w \subseteq S$ が閉じていて ($B \in S$ と $w \vdash_{\mathrm{i}} B$ の場合は $B \in w$)、一貫性があり ($w \nvdash_{\mathrm{i}} \bot$)、素数である ($B \vee C \in w$ の場合は $B \in w$ または $C \in w$) 場合、その集合を $S$ の *素数理論* と呼びます。 $A$ の *標準モデル* は、その世界として $S$ の主理論、その次数として包含、そして $V(w)$ としての $w$ の変数を持ちます。

::: lemma lem:cuho-prime (プライムエクステンション)
$\Delta \subseteq S$ と $C \in S$ を $\Delta \nvdash_{\mathrm{i}} C$ にします。次に、$w \nvdash_{\mathrm{i}} C$を伴う$S$の素数理論$w \supseteq \Delta$があります。
:::

::: proof
$v$ と $\Delta \subseteq v \subseteq S$ および $v \nvdash_{\mathrm{i}} C$ (うち $\Delta$ が 1 つ) のうち、最大のもの $w$ を取得します。 $S$ は有限であるため、1 つあります。これは閉じられます。$w \vdash_{\mathrm{i}} B$ と $B \in S$ および $B \notin w$ の場合、$w$ が最大であるため $w \cup \{B\} \vdash_{\mathrm{i}} C$、カットすると $w \vdash_{\mathrm{i}} C$ が得られますが、これは false です。一貫性があります: $w \vdash_{\mathrm{i}} \bot$ の場合は、$w \vdash_{\mathrm{i}} C$ by ${\bot}\mathrm{E}$。これは素数です。$B \vee B' \in w$ と $B \notin w$ および $B' \notin w$ の場合、$w$ が最大であるため、$w \cup \{B\} \vdash_{\mathrm{i}} C$ および $w \cup \{B'\} \vdash_{\mathrm{i}} C$ となり、${\vee}\mathrm{E}$ は $w \vdash_{\mathrm{i}} C$ になります。
:::

::: lean lem:cuho-prime
:::

::: lemma lem:cuho-truth (真理補題)
$A$ の標準モデルでは、各素数理論 $w$ および各 $B \in S$: $B \in w$ の場合およびその場合に限り、$w \Vdash B$。
:::

::: proof
$B$ の誘導により。変数の場合、これは $V$ の定義です。 $\bot$ の場合: $w$ が一貫しているため、世界では $\bot$ と $\bot \notin w$ を強制法しません。 $B \wedge C$ の場合: $w$ が閉じられ、$B$ と $C$ が $S$ にあるため、ルール ${\wedge}\mathrm{E}$ と ${\wedge}\mathrm{I}$ は、$B \in w$ と $C \in w$ であり、帰納法仮説が適用される場合に限り、$B \wedge C \in w$ を与えます。 $B \vee C$ の場合: $B \vee C \in w$ の場合、$w$ は素数であるため、$B \in w$ または $C \in w$。 $B \in w$の場合、$w \vdash_{\mathrm{i}} B \vee C$×${\vee}\mathrm{I}$、つまり$B \vee C \in w$、$C$についても同様です。

$B \to C$ については、まず $B \to C \in w$ とし、$v \supseteq w$ を $v \Vdash B$ の素数理論とします。次に、帰納法仮説による $B \in v$、そして $B \to C \in v$、つまり ${\to}\mathrm{E}$ と $C \in v$ による $v \vdash_{\mathrm{i}} C$。帰納法仮説により、$v \Vdash C$。ということで$w \Vdash B \to C$。では、$B \to C \notin w$ にしましょう。 $w$ が閉じているため、$w \nvdash_{\mathrm{i}} B \to C$、そして $w \cup \{B\} \nvdash_{\mathrm{i}} C$ になります。そうでない場合、${\to}\mathrm{I}$ は $w \vdash_{\mathrm{i}} B \to C$ を与えるからです。 @lem:cuho-prime によって、$v \nvdash_{\mathrm{i}} C$ を伴う素数理論 $v \supseteq w \cup \{B\}$ が存在するため、$C \notin v$ になります。帰納仮説によると、$v \Vdash B$、$v \nVdash C$、および $v \geq w$。つまり$w \nVdash B \to C$。
:::

::: lean lem:cuho-truth
:::

::: proof
@thm:cuho-kripke-completeの。正規モデルはクリプキ モデルです。包含は半順序であり、$w \subseteq v$ は $V(w) \subseteq V(v)$ を与えます。最大でも $2^{s}$ ワールドしかありません。 $\nvdash_{\mathrm{i}} A$ の場合、@lem:cuho-prime と $\Delta = \emptyset$ および $C = A$ により、素数理論 $w$ と $A \notin w$、および @lem:cuho-truth、$w \nVdash A$ が得られます。
:::

関数 `Canonical` は、$\vee$ を使用しない数式の正規モデルを構築します。このモデルでは、すべての閉じた一貫した集合が素数になります。 $w_1 \to \cdots \to w_k \to B$ の式で @sec:cuho-inhabitation を検索することにより、$w \vdash_{\mathrm{i}} B$ を決定します。ここで、$w_1, \dots, w_k$ は $w$ の式です。 `ExampleCanonical` は、部分式が $\neg\neg p \to p$、$\neg\neg p$、$\neg p$、$p$、および $\bot$ である $\neg\neg p \to p$ 用にそれを構築し、各ワールドが $\neg\neg p \to p$ を強制法するかどうかを出力します。

```text
w0 = {}  false
w1 = {¬¬p → p}  true
w2 = {¬¬p}  false
w3 = {¬¬p → p, ¬p}  true
w4 = {¬¬p → p, ¬¬p, p}  true
w0 {}; w1 > w0 {}; w2 > w0 {}; w3 > w1 {}; w4 > w1, w2 {p}
```

@fig:cuho-canonical がモデルを描きます。ワールド $w_2$ は $\neg\neg p$ を知っていますが、$p$ は知りません。また、その上の $w_4$ は $p$ を知っています。したがって、$w_2$ は $\neg\neg p \to p$ を強制法しません。また、その下の $w_0$ も強制法しません。これは、より大きなモデルの内部にある、再び 2 世界の対抗モデルです。

::: figure fig:cuho-canonical {fig=f7-cuho-canonical width=0.8}
$\neg\neg p \to p$の正規モデル。それぞれの世界は 5 つの部分公式の主要な理論であり、その公式を含むボックスとして描かれています。下のワールドが上のワールドのサブセットであり、間にワールドがない場合、線は 2 つのワールドを結びます。 $\neg\neg p \to p$、$w_0$、$w_2$ を強制法しないワールドにはマークが付けられています。 $p$ を含むのは $w_4$ のみです。
:::

この定理は、すべての公式に有効な 2 番目の決定方法を提供します。定理の証明により、$A$ は、$A$ の正規モデルのすべての世界が $A$ を強制法する場合にのみ導出可能です。

@exr:cuho-glue は論理和特性自体をモデルで証明します。

::: check chk:cuho-kripke
1. $w_1$ でのみ $p$ を持つ 2 ワールド モデルでは、どのワールドが $\neg p$、$\neg\neg p$、$p \to \neg\neg p$ を強制法しますか?
2. $(\neg q \to \neg p) \to p \to q$ を否定するモデルを見つけて、その理由を述べてください。
3. なぜ 1 つの世界を持つモデルが古典的なトートロジーを決して否定しないのでしょうか?
:::
