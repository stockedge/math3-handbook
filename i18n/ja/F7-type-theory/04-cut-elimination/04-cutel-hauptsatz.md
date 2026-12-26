---
title: カット除去
---

このセクションでは、ゲンツェンの論文 [@gentzen1935] の主定理であるハウプトザッツを証明します。その証拠は、一度に 1 つずつカットを削除するプログラムであり、コストが示されています。つまり、派生は指数関数的に増大する可能性があります。

::: theorem thm:cutel-hauptsatz (Hauptsatz, Gentzen) {lean="none: the proof of cut elimination by induction on the cut formula and the heights is long"}
シーケンスが LJ + Cut で導出可能であれば、LJ でも導出可能です。
:::

定理は **カット消去** です。その核心は、敷地内にカットがない 1 つのカットに関する補題です。接続詞の数 $|D|$ によって式 $D$ を測定し、高さ $h(d)$ (@def:cutel-height) によって派生 $d$ を測定します。

::: lemma lem:cutel-cut (One cut) {lean="none: the proof that removes one cut by induction on the cut formula and the heights is long"}
LJ で $d_1$ が $\Gamma \Rightarrow D$ を導出し、$d_2$ が $\Gamma, D \Rightarrow C$ を導出する場合、$\Gamma \Rightarrow C$ は LJ で導出可能です。
:::

::: proof
辞書順での $(|D|, h(d_1) + h(d_2))$ ペアの帰納。このクレームは、接続語が少なく任意の高さを持つカット フォーミュラ、および高さの合計がより小さい同じカット フォーミュラに使用できます。 3つのケースがあります。

*ケース 1: $d_1$ は公理または左ルールで終了します。* その後、$D$ は $d_1$ の最後のルールに関与せず、カットは $d_1$ に移動します。 $d_1$ が公理 $\Gamma', p \Rightarrow p$ である場合、$D = p$ は $\Gamma$ 内にあり、短縮 (@thm:cutel-admissible) により $\Gamma, D \Rightarrow C$ は $\Gamma \Rightarrow C$ になります。 $d_1$ が $\mathrm{L}{\bot}$ の場合、$\bot$ は $\Gamma$ 内にあり、$\Gamma \Rightarrow C$ は $\mathrm{L}{\bot}$ のインスタンスになります。 $d_1$ が $A \wedge B$ 上の $\mathrm{L}{\wedge}$ で終わる場合、$\Gamma = \Gamma', A \wedge B$ では、その前提によって $\Gamma', A, B \Rightarrow D$ が導出され、反転 (@prop:cutel-inversion) によって $d_2$ が $\Gamma', A, B, D \Rightarrow C$ のそれ以上の導出に変わります。高さの合計が小さい帰納法仮説では $\Gamma', A, B \Rightarrow C$ が得られ、$\mathrm{L}{\wedge}$ では $\Gamma \Rightarrow C$ が得られます。ルール $\mathrm{L}{\vee}$ と $\mathrm{L}{\to}$ は同じです。つまり、右側が $d_2$ に対して反転された $D$ である各前提を切り取り、$\mathrm{L}{\to}$ の左側の前提をそのまま保持します。

*ケース 2: $d_1$ は右側のルールで終了しますが、$d_2$ は $D$ に作用する左側のルールでは終了しません。* 現在、$D$ は複合されており、カットは $d_2$ に移動します。 $d_2$ が公理の場合、そのアトム $C$ は $\Gamma, D$ 内にあり、$D$ ではないため、$\Gamma$ 内にあり、$\Gamma \Rightarrow C$ は公理です。 $\mathrm{L}{\bot}$も同様です。 $d_2$が正しいルールで終わった場合、$\mathrm{R}{\to}$の前提$\Gamma, D, A \Rightarrow B$に対して$d_1$を$A$で弱体化した後、各前提に対して$d_1$を切ってルールを適用します。 $d_2$ が $\Gamma$ の式 $E$ の左ルールで終了する場合、各前提には依然として左に $D$ があります。その前提の左側に反転した $d_1$ (または、$\mathrm{L}{\to}$ の左側の前提の場合は $d_1$ 自体) に対してそれをカットし、ルールを適用します。これらの各カットのカット式は $D$ で、$d_1$ からの導出は $d_1$ より高くなく、$d_2$ の前提は $d_2$ より低くなります。

*ケース 3: $d_1$ は $D$ の右側のルールで終了し、$d_2$ は $D$ の左側のルールで終了します。* カットは *原則* であり、$D$ の部分のカットで置き換えます。

$D = A \wedge B$ の場合、$d_1$ の前提から $\Gamma \Rightarrow A$ および $\Gamma \Rightarrow B$ が導出され、$d_2$ の前提から $\Gamma, A, B \Rightarrow C$ が導出されます。 $\Gamma, B \Rightarrow A$ (弱体化) と $\Gamma, B, A \Rightarrow C$ の間の $A$ のカットは $\Gamma, B \Rightarrow C$ となり、$B$ と $\Gamma \Rightarrow B$ のカットは $\Gamma \Rightarrow C$ になります。どちらのカットフォーミュラも、$D$ より接続詞が少なくなります。

$D = A \vee B$ と $d_1$ が $\mathrm{R}{\vee}_1$ で終わる場合、その前提は $\Gamma \Rightarrow A$ を導き出し、$d_2$ の左側の前提 $\Gamma, A \Rightarrow C$ による $A$ のカットは $\Gamma \Rightarrow C$ を与えます。ルール $\mathrm{R}{\vee}_2$ は $B$ と同じです。

$D = A \to B$ の場合、$d_1$ の前提から $\Gamma, A \Rightarrow B$ が導出され、$d_2$ の前提から $\Gamma, A \to B \Rightarrow A$ と $\Gamma, B \Rightarrow C$ が導出されます。 $D$ のカットを 3 つのカットに置き換えます。

1. $d_1$ と $d_2$ の左側の前提の間の $D$ をカットすると、$\Gamma \Rightarrow A$ が得られます。カット式は同じですが、$d_2$ の前提条件は $d_2$ よりも低くなります。
2. $\Gamma \Rightarrow A$ のこの導出と $d_1$ の前提 $\Gamma, A \Rightarrow B$ の間の $A$ のカットにより、$\Gamma \Rightarrow B$ が得られます。
3. $\Gamma \Rightarrow B$ と $d_2$ の正しい前提 $\Gamma, B \Rightarrow C$ の間の $B$ をカットすると、$\Gamma \Rightarrow C$ が得られます。

2 番目と 3 番目のカットには、$|A| < |D|$ および $|B| < |D|$ 以降の誘導で許可される任意の高さの敷地があります。帰納法仮説では、各カットが順番に削除されます。
:::

@fig:cutel-principal は暗示のケースを描きます。ケース 1 と 2 と同様に、導出が大きくなる可能性があります。導出 $d_1$ は 2 回使用されます。1 回目は最初の新しいカットで、もう 1 回はその前提を介して 2 番目のカットで使用されます。

::: figure fig:cutel-principal {fig=f7-cutel-principal width=1.0}
$A \to B$で元本カット。上のカット: 左側の前提 $d_1$ は、$\Gamma, A \Rightarrow B$ の派生 $f_1$ からの $\mathrm{R}{\to}$ で終わり、右側の前提 $d_2$ は、$\Gamma, A \to B \Rightarrow A$ の派生 $e_1$ および $\Gamma, B \Rightarrow C$ の $e_2$ からの $\mathrm{L}{\to}$ で終わります。下は、それを置き換える@lem:cutel-cutの証明の3つのカットです。最初に再び $A \to B$ のカットが来ますが、下位の前提条件 $e_1$ に対してです。次に、$A$ を $f_1$ でカットします。次に、$B$ を $e_2$ でカットします。各カットの名前の横にカットの配合が記載されています。
:::

::: proof (@thm:cutel-hauptsatz の)
カット数の誘導。派生にカットがある場合は、その上にカットのないカットを取得します。その前提は LJ での派生であるため、@lem:cutel-cut はカットとその上の派生を、同じ終了シーケンスを持つ LJ での派生で置き換えます。新しい派生ではカットが 1 つ減ります。
:::

## プログラム

補題の証明は、同じ 3 つのケースを使用した関数 `elim` です。

```go file=examples/F7/seq/cut.go region=cutel-elim
// elim takes cut-free derivations d1 of Γ ⇒ D and d2 of Γ, D ⇒ C and gives a cut-free derivation of Γ ⇒ C, by the
// cases of the proof of lem:cutel-cut: d1 does not end with a rule for D (the cut moves up into d1); d2 does
// not end with a rule for D (the cut moves up into d2); or both do, and the cut is replaced by cuts on the parts
// of D. Each call is one step; steps counts them.
func elim(d1, d2 *Deriv, steps *int) *Deriv {
    *steps++
    g, dd, c := d1.Seq.Gamma, d1.Seq.C, d2.Seq.C
    switch d1.Rule {
    case Ax: // D is an atom of Γ: contract the two copies in d2
        return Contract(d2, dd)
    case LBot:
        return mk(g, c, LBot, nil)
    case LAnd:
        return mk(g, c, LAnd, d1.Main, elim(d1.Prem[0], InvAnd(d2, d1.Main), steps))
    case LOr:
        r0 := elim(d1.Prem[0], InvOr(d2, d1.Main, 0), steps)
        r1 := elim(d1.Prem[1], InvOr(d2, d1.Main, 1), steps)
        return mk(g, c, LOr, d1.Main, r0, r1)
    case LImp:
        return mk(g, c, LImp, d1.Main, d1.Prem[0], elim(d1.Prem[1], InvImpL(d2, d1.Main), steps))
    }
    // d1 ends with the right rule for D
    if !acts(d2, dd) {
        switch d2.Rule {
        case Ax:
            return mk(g, c, Ax, c)
        case LBot:
            return mk(g, c, LBot, nil)
        case RAnd, ROr1, ROr2:
            prem := make([]*Deriv, len(d2.Prem))
            for i, p := range d2.Prem {
                prem[i] = elim(d1, p, steps)
            }
            return mk(g, c, d2.Rule, nil, prem...)
        case RImp:
            return mk(g, c, RImp, nil, elim(Weaken(d1, c.A), d2.Prem[0], steps))
        case LAnd:
            return mk(g, c, LAnd, d2.Main, elim(InvAnd(d1, d2.Main), d2.Prem[0], steps))
        case LOr:
            r0 := elim(InvOr(d1, d2.Main, 0), d2.Prem[0], steps)
            r1 := elim(InvOr(d1, d2.Main, 1), d2.Prem[1], steps)
            return mk(g, c, LOr, d2.Main, r0, r1)
        }
        // L→ on a formula M of Γ: the left premise keeps Γ, the right one has B for M
        r0 := elim(d1, d2.Prem[0], steps)
        r1 := elim(InvImpL(d1, d2.Main), d2.Prem[1], steps)
        return mk(g, c, LImp, d2.Main, r0, r1)
    }
    // both premises end with a rule for D: cut on the parts of D
    switch dd.Kind {
    case cuho.And: // Γ ⇒ A and Γ ⇒ B against Γ, A, B ⇒ C
        r := elim(Weaken(d1.Prem[0], dd.B), d2.Prem[0], steps) // Γ, B ⇒ C
        return elim(d1.Prem[1], r, steps)
    case cuho.Or: // Γ ⇒ A against Γ, A ⇒ C, or Γ ⇒ B against Γ, B ⇒ C
        side := 0
        if d1.Rule == ROr2 {
            side = 1
        }
        return elim(d1.Prem[0], d2.Prem[side], steps)
    }
    // Γ, A ⇒ B against Γ, A → B ⇒ A and Γ, B ⇒ C
    a := elim(d1, d2.Prem[0], steps)  // Γ ⇒ A, a cut on D with a lower d2
    b := elim(a, d1.Prem[0], steps)   // Γ ⇒ B, a cut on A
    return elim(b, d2.Prem[1], steps) // Γ ⇒ C, a cut on B
}
```

::: algorithm alg:cutel-eliminate (Eliminate the cuts) {lean="none: the algorithm needs the removal of one cut, lem:cutel-cut, which is not yet in Lean"}
入力: LJ + Cut の導出 $d$。出力: 同じエンド シークエントの LJ での派生、および各カットの記録。

1. $d$ の最後のルールの各前提の導出を、このアルゴリズムに基づく結果で置き換えて、前提がカットされないようにします。
2. 最後のルールがカットでない場合は、新しい前提を使用して $d$ を返します。
3. カットの場合は、@lem:cutel-cut (関数 `elim`) の手順を 2 つの前提に適用します。切断式、敷地のサイズ、ステップ数、結果のサイズを記録し、結果を返します。
:::

```go file=examples/F7/seq/cut.go region=cutel-eliminate
// Eliminate removes every cut of d, the upper cuts first, and records each one.
func Eliminate(d *Deriv) (*Deriv, []CutStep) {
    var log []CutStep
    var walk func(d *Deriv) *Deriv
    walk = func(d *Deriv) *Deriv {
        prem := make([]*Deriv, len(d.Prem))
        for i, p := range d.Prem {
            prem[i] = walk(p)
        }
        if d.Rule != Cut {
            return mk(d.Seq.Gamma, d.Seq.C, d.Rule, d.Main, prem...)
        }
        steps := 0
        r := elim(prem[0], prem[1], &steps)
        r = mk(d.Seq.Gamma, d.Seq.C, r.Rule, r.Main, r.Prem...)
        log = append(log, CutStep{d.Main, prem[0].Size(), prem[1].Size(), r.Size(), steps})
        return r
    }
    return walk(d), log
}
```

@sec:cutel-translation の導出では、`seq -cut` は導出後にカット、カットフリー導出、およびその項の記録を続けます。

```text
cut on q ∧ p: premises of 5 and 2 rules, 5 steps, 2 rules after
cut-free: rules 3
R→   ⇒ p ∧ q → q
  L∧   p ∧ q ⇒ q
    Ax   p, q ⇒ q
term: λx1:p ∧ q.snd x1
```

手順はこれらです。左側の前提は $\mathrm{R}{\wedge}$ で終了し、右側の前提は $q \wedge p$ の $\mathrm{L}{\wedge}$ で終了するため、カットがプリンシパルになります (ケース 3)。 $q$ でのカットになり、次に $p$ でのカットになります。 $q$ のカットには、$p \wedge q$ の $\mathrm{L}{\wedge}$ で終わる左前提があるため、上に移動し (ケース 1)、公理 $p, q \Rightarrow q$ と一致し、短縮形になります。 $p$ のカットも同様です。全部で 5 つの呼び出しが公理上で $\mathrm{L}{\wedge}$ を残し、その項は第 3 章の縮小によって得られる標準形式 $\lambda x_1{:}p \wedge q.\operatorname{snd} x_1$ です。 @fig:cutel-opening は 2 つの派生を描画します。

## 切り傷を取り除くのにかかる費用

カットは補題であり、それを削除することは、それが使用される各場所で補題を再度証明することを意味します。補題が 2 つの分岐で使用される場合、その証明はコピーされ、補題の証明で別の補題が 2 回使用される場合、コピーは増加します。これがあらゆるレベルで発生する一連のシーケンスを次に示します。

$n \geq 0$ の場合、$\Gamma_n$ を $q_0$ とのマルチセットとし、$i = 1, \ldots, n$ の場合は次の式とします。
$$ a_i \vee b_i, \qquad q_{i-1} \to a_i \to q_i, \qquad q_{i-1} \to b_i \to q_i, $$
すべて異なる原子を持っています。後続の $\Gamma_n \Rightarrow q_n$ は導出可能です。$q_{i-1}$ から、$a_i \vee b_i$ でケースを分割すると、両方のケースで $q_i$ が得られます。関数 `Family` の導出 $D_n$ は、各 $q_i$ を補題として 1 回証明し、次のように切り込みます。
$$ \dfrac{L_1 \qquad \dfrac{L_2 \qquad \dfrac{\vdots}{\Gamma_n, q_1, q_2 \Rightarrow q_n}}{\Gamma_n, q_1 \Rightarrow q_n}\ \mathrm{Cut}}{\Gamma_n \Rightarrow q_n}\ \mathrm{Cut} $$
ここで、$L_i$ は、$a_i \vee b_i$ 上の $\mathrm{L}{\vee}$ を使用した $\Gamma_n, q_1, \ldots, q_{i-1} \Rightarrow q_i$ と、$q_{i-1} \to a_i \to q_i$ および $a_i \to q_i$ 上の $\mathrm{L}{\to}$ を使用した $a_i$ の分岐で、3 つの公理にわたって $\Gamma_n, q_1, \ldots, q_{i-1} \Rightarrow q_i$ を導出します。 $b_i$のブランチも同じです。右列の一番上は公理 $\Gamma_n, q_1, \ldots, q_n \Rightarrow q_n$ です。

::: proposition prop:cutel-growth (Growth of cut elimination) {lean="none: the count of the rules that the algorithm makes needs the cut elimination algorithm, which is not yet in Lean"}
派生 $D_n$ には、$n$ カットと $12n + 1$ ルールがあります。 @alg:cutel-eliminate がそこから作成するカットフリー導出には、$10 \cdot 2^n - 9$ ルールがあります。
:::

::: proof
各補題 $L_i$ には、$11$ ルール、つまり $\mathrm{L}{\vee}$ と $5$ の 2 つの分岐があります。そのカットにより、各レベルには $12$ ルールがあり、最上位の公理は $12n + 1$ になります。

$r_i$ を、アルゴリズムが $q_{i-1}$ のカットの上の $D_n$ の部分、つまり $q_i$ のカットから始まる部分から作成するカットフリー導出のサイズとします。したがって、最上位の公理は $r_{n+1} = 1$ となり、答えは $r_1$ となります。アルゴリズムは最初に上部カットを削除するため、$q_i$ のカットは $L_i$ と、サイズ $r_{i+1}$ のカットフリー派生 $R$ に適用されます。 $R$ のルールは、レベル $i$ または $q_i$ の式には作用しないため、これらの式の反転と $q_i$ の短縮は、$R$ の左側のみを変更し、サイズは変更しません。ここで、$L_i$ は、左側のルール (ケース 1) である $\mathrm{L}{\vee}$ で終わるため、カットは、$R$ の 2 つの反転コピーに対して、両方の分岐に移動します。各分岐で、カットは $\mathrm{L}{\to}$ を 2 回通過し、毎回左の前提の公理を維持し、$R$ の短縮形となる公理 $q_i \Rightarrow q_i$ と一致します。各ブランチには $2 + 2 + r_{i+1}$ ルールが与えられ、$\mathrm{L}{\vee}$ では、
$$ r_i = 2 r_{i+1} + 9. $$
つまり、$r_i + 9 = 2 (r_{i+1} + 9)$、および$r_1 + 9 = 2^n (r_{n+1} + 9) = 10 \cdot 2^n$です。
:::

コマンド `seq -growth 10` は、$n = 0, \ldots, 10$ の $D_n$ を構築し、そのカットを削除し、$\Gamma_n \Rightarrow q_n$ 上で @sec:cutel-g4ip の証明者も実行します。

```text
n  cuts  rules  cut-free  G4ip
0  0     1      1         1
1  1     13     11        9
2  2     25     31        27
3  3     37     71        75
4  4     49     151       195
5  5     61     311       483
6  6     73     631       1155
7  7     85     1271      2691
8  8     97     2551      6147
9  9     109    5111      13827
10 10    121    10231     30723
```

@fig:cutel-growth は 3 つの列をプロットします。この命題は、1 つのアルゴリズムの出力に関するものです。 $\Gamma_n \Rightarrow q_n$ のすべてのカットフリー導出が大きいとは言えませんし、ここではそれを証明しません。 $n = 3$ 以降、G4ip が検出する導出はさらに大きくなり、証明者が補題なしで論理和に基づいて分割するため、カットフリー列に対する比率が $n$ (@exr:cutel-growth-g4ip) とともに増加します。 $D_n$ の各カットにはカットの式としてアトムがあるため、成長は主なケースからではなくコピーから生じます。複合カット式と述語ロジックを使用すると、成長はさらに大きくなる可能性があります。 [@troelstra2000] は境界を与えます。

::: figure fig:cutel-growth {fig=f7-cutel-growth width=0.8}
$n = 0, \ldots, 10$ の対数スケールでの $\Gamma_n \Rightarrow q_n$ の 3 つの派生サイズ。それらは、$n$ カットを含む導出 $D_n$ ($12n + 1$ ルール)、それから @alg:cutel-eliminate によって作成されたカットフリー導出 ($10 \cdot 2^n - 9$ ルール)、および証明者 G4ip によって見つかった導出です。値は `seq -growth 10` によって出力される値です。
:::

::: check chk:cutel-hauptsatz
1. @lem:cutel-cut の証明で、左の前提が公理 $p \Rightarrow p$ であるカットに当てはまるのはどれですか?それは何になるでしょうか？
2. $p \vee q$ の元本カットには、$\mathrm{R}{\vee}_2$ で終わる左前提があります。どのカットがそれを置き換えますか？
3. @prop:cutel-growth による、$n = 11$ のカットフリー導出のサイズはどれくらいですか?
:::
