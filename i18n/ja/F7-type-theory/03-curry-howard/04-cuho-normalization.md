---
title: 証明の正規化
---

導出では、接続詞を導入し、すぐにそれを再度分解するという回りくどい方法で式を証明できます。このセクションでは、このようなステップを迂回と呼び、迂回を削除することが証明項を短縮するステップであることを示します。次に、第 2 章の正規化定理を使用して、すべての導出が回り道なしで行えることを証明します。回り道をせずに導出するには、証明する内容の部分式のみを使用します。次の 3 つの事実がわかります。直観的なロジックは一貫しており、論理和の性質があり、@sec:cuho-inhabitation の検索では通常の項のみを調べることができます。

## 迂回路

大前提 $A \to B$ が ${\to}\mathrm{I}$ によって導出された、${\to}\mathrm{E}$ で終わる導出を見てください。前提 $A \to B$ は、ラベル $n$ の仮定 $A$ からの $B$ の派生 $D$ から派生し、前提 $A$ は派生 $E$ から派生します。 2 つのルールを使用せず、$A \to B$ が発生しなくても、同じ $B$ を導出できます。$D$ では、ラベル $n$ を持つ各リーフ $A$ の代わりに $E$ のコピーを置きます。用語的には、最初の導出は $(\lambda x_n{:}A.M) N$、2 番目の導出は $M[x_n := N]$ であるため、変更は $\beta$ ステップになります。

他の接続詞にも同じ種類の迂回路があり、$\bot$ と $\vee$ から派生したさらに 2 種類があります。用語の表記において、「消去」は $M N$、$\operatorname{fst} M$、$\operatorname{snd} M$、$\operatorname{case} M \operatorname{of} \operatorname{inl} x \Rightarrow N_1 \mid \operatorname{inr} y \Rightarrow N_2$、$\operatorname{abort}_A M$ のいずれかの形式の用語であり、$M$ はその「主要部分」です。ルールの大前提の用語です。 *紹介* は、$\lambda x{:}A.M$、$\langle M, N \rangle$、$\operatorname{inl}_B M$、$\operatorname{inr}_A M$ のいずれかの形式の用語です。主要部分 $M$ を含む消去 $E[M]$ は、消去が $M$ に与える影響を示します (たとえば、$E[M] = M N$ または $E[M] = \operatorname{fst} M$)。

::: definition def:cuho-detour (迂回路)
証明項の **迂回** は 3 種類のうちの 1 つの部分項であり、それぞれの種類には還元があります。

1. 同じ接続詞の導入が主な部分である消去法。削減内容は、
$$ (\lambda x{:}A.M) N \to M[x := N], \qquad \operatorname{fst} \langle M, N \rangle \to M, \qquad \operatorname{snd} \langle M, N \rangle \to N, $$
$$ \operatorname{case} (\operatorname{inl}_B M) \operatorname{of} \operatorname{inl} x \Rightarrow N_1 \mid \operatorname{inr} y \Rightarrow N_2 \to N_1[x := M], $$
$\operatorname{inr}_A M$ と $N_2[y := M]$ についても同様です。 $\to$、$\wedge$、$\vee$ の種類の迂回を私たちは呼びます。
2. $\bot$ の種類の、主な部分が中止である除去 $E[\operatorname{abort}_B M]$。 $E[\operatorname{abort}_B M]$ のタイプが $C$ の場合、そのリダクションは $\operatorname{abort}_C M$ です。
3. 主な部分が $\vee\mathrm{c}$ の種類のケースである除去 $E[\operatorname{case} M \operatorname{of} \operatorname{inl} x \Rightarrow N_1 \mid \operatorname{inr} y \Rightarrow N_2]$。その縮小は $\operatorname{case} M \operatorname{of} \operatorname{inl} x \Rightarrow E[N_1] \mid \operatorname{inr} y \Rightarrow E[N_2]$ で、$E$ で解放されている場合は、最初に $x$ と $y$ の名前が変更されます。

ステップ $M \to M'$ は、$M$ の 1 つの迂回をその削減によって置き換えます。証明項に回り道がない場合、その証明項は *正常* です。証明項に迂回路があるか正規である場合、導出には迂回路があるか正規です。
:::

::: lean def:cuho-detour
:::

3 番目の種類のステップは、*通勤変換* です。 ${\vee}\mathrm{E}$ を使用した導出では、$C$ を 2 回 (各ブランチで 1 回) 導出し、ルールの下で $C$ を削除します。変換により消去が 2 つの分岐に移動され、そこで $C$ の導入に遭遇し、第 1 種の迂回が形成される可能性があります。これらの手順がなければ、通常の項は依然として格の分岐に接続詞を導入し、格の下で接続詞を削除する可能性があり、以下の部分式のプロパティは失敗します。

各ステップでは型が保持されます。最初の種類の証明は、置換補題 (@prop:stlc-substitution) を使用した @thm:stlc-subject-reduction の証明です。他の 2 種類の場合、reduct は用語と同じ規則に従って、別の順序で型付けされます。したがって、@thm:cuho-curry-howard によって、ステップは $A$ の導出を、同じまたはそれ以下の未解決の仮定からの $A$ の別の導出に変換します。

@fig:cuho-detour は、$\wedge$ のような迂回路を示します。この導出により、$q \wedge p$ のペア $\langle \operatorname{snd} x_1, \operatorname{fst} x_1 \rangle$ が形成され、その前半 ($\operatorname{snd} x_1$) が取得されます。通常導出は$x_1$の後半を一気に取ります。

::: figure fig:cuho-detour {fig=f7-cuho-detour width=1.0}
迂回路とその撤去。左側は、証明項 $\lambda x_1{:}p \wedge q.\operatorname{fst} \langle \operatorname{snd} x_1, \operatorname{fst} x_1 \rangle$ を使用した $p \wedge q \to q$ の導出です。ルール ${\wedge}\mathrm{I}$ は $q \wedge p$ を形成し、その下のルール ${\wedge}\mathrm{E}$ は再び $q$ を取り出します。迂回路の2つのルールが記されています。右側は、証明項 $\lambda x_1{:}p \wedge q.\operatorname{snd} x_1$ を使用した 1 ステップ後の正規導出です。 $p$ を派生したブランチはなくなりました。
:::

## ノーマライザー

ノーマライザーは、第 1 章のリデューサーが $\beta$-redexes で行うように、左端の最も外側の迂回を迂回がなくなるまで縮小し、各迂回の種類を出力します。

::: algorithm alg:cuho-normalize (証明項を正規化する)
入力: 証明項 $M$ と $\Gamma \vdash M : A$、およびステップ数の制限。出力: $M$ からのリダクションの条件と各ステップの種類。

1. $M$ が迂回路の場合は、@def:cuho-detour のように、迂回路を短縮値に置き換えます。 $\bot$ という種類のリダクトは、コンテキスト $\Gamma$ によって与えられる $M$ のタイプを使用します。
2. それ以外の場合は、検索が $\lambda$ の下またはケースの分岐に入るときに、$\Gamma$ がバインド変数によって拡張された $M$ の部分で最も左の最も外側の迂回路を見つけて、それを置き換えます。
3. 回り道がなくなるまで、または限界に達するまで繰り返します。
:::

::: lean alg:cuho-normalize
:::

```go file=examples/F7/cuho/normalize.go region=cuho-detour
// contract gives the reduct of m if m is a detour, with the kind of the detour: an introduction followed by the
// elimination of the same connective (→, ∧, ∨), an elimination of the conclusion of ⊥E (⊥), or an elimination of
// the conclusion of ∨E (∨c, a commuting conversion). The context g gives the types of the free variables.
func contract(g Context, m *Term) (*Term, string) {
    if !elim(m) {
        return nil, ""
    }
    p := m.M
    switch {
    case m.Kind == App && p.Kind == Lam:
        return Subst(p.M, p.X, m.N), "→"
    case m.Kind == Fst && p.Kind == Pair:
        return p.M, "∧"
    case m.Kind == Snd && p.Kind == Pair:
        return p.N, "∧"
    case m.Kind == Case && p.Kind == Inl:
        return Subst(m.N, m.X, p.M), "∨"
    case m.Kind == Case && p.Kind == Inr:
        return Subst(m.P, m.Y, p.M), "∨"
    case p.Kind == Abort:
        a, err := TypeOf(g, m)
        if err != nil {
            panic(err)
        }
        return &Term{Kind: Abort, T: a, M: p.M}, "⊥"
    case p.Kind == Case:
        // E[case M of inl x ⇒ N | inr y ⇒ P] becomes case M of inl x ⇒ E[N] | inr y ⇒ E[P]; x and y are renamed
        // first if E has them free.
        avoid := FreeVars(m)
        c := *p
        if avoid[c.X] {
            z := fresh(c.X, avoid)
            c.N, c.X = Subst(c.N, c.X, Va(z)), z
        }
        if avoid[c.Y] {
            z := fresh(c.Y, avoid)
            c.P, c.Y = Subst(c.P, c.Y, Va(z)), z
        }
        e1, e2 := *m, *m
        e1.M, e2.M = c.N, c.P
        c.N, c.P = &e1, &e2
        return &c, "∨c"
    }
    return nil, ""
}

// Step contracts the leftmost outermost detour of m. It gives the reduct, the kind of the detour and its path, a
// string of 1, 2 and 3 for the parts M, N and P; ok is false if m is normal.
func Step(g Context, m *Term) (r *Term, kind, path string, ok bool) {
    if r, kind := contract(g, m); r != nil {
        return r, kind, "", true
    }
    parts := []**Term{&m.M, &m.N, &m.P}
    for i, q := range parts {
        if *q == nil {
            continue
        }
        h := g
        switch {
        case m.Kind == Lam && i == 0:
            h = g.extend(m.X, m.T)
        case m.Kind == Case && i > 0:
            s, err := TypeOf(g, m.M)
            if err != nil {
                panic(err)
            }
            if i == 1 {
                h = g.extend(m.X, s.A)
            } else {
                h = g.extend(m.Y, s.B)
            }
        }
        if s, kind, path, ok := Step(h, *q); ok {
            c := *m
            *([]**Term{&c.M, &c.N, &c.P}[i]) = s
            return &c, kind, fmt.Sprint(i+1) + path, true
        }
    }
    return m, "", "", false
}

// Normalize contracts detours, leftmost outermost first, until none is left or limit steps are done. It gives the
// terms of the reduction and the kinds of the steps.
func Normalize(g Context, m *Term, limit int) ([]*Term, []string, bool) {
    terms, kinds := []*Term{m}, []string{}
    for len(kinds) < limit {
        r, kind, _, ok := Step(g, m)
        if !ok {
            return terms, kinds, true
        }
        m = r
        terms, kinds = append(terms, m), append(kinds, kind)
    }
    return terms, kinds, false
}
```

`ExampleTrace` は 2 つの縮小を印刷します。 1 つ目は $\to$ という種類の迂回路と $\wedge$ という種類の迂回です。 2 つ目は通勤変換から始まり、ケースの 1 つの適用から $\to$ のような 2 つの迂回を行います。

```text
0  → detour   λz:p ∧ (p → q).(λx:p.snd z x) (fst ⟨fst z, snd z⟩)
1  ∧ detour   λz:p ∧ (p → q).snd z (fst ⟨fst z, snd z⟩)
2  normal     λz:p ∧ (p → q).snd z (fst z)
0  ∨c detour  λz:p ∨ p.λw:q.(case z of inl x ⇒ λv:q.⟨x, v⟩ | inr y ⇒ λv:q.⟨y, w⟩) w
1  → detour   λz:p ∨ p.λw:q.case z of inl x ⇒ (λv:q.⟨x, v⟩) w | inr y ⇒ (λv:q.⟨y, w⟩) w
2  → detour   λz:p ∨ p.λw:q.case z of inl x ⇒ ⟨x, w⟩ | inr y ⇒ (λv:q.⟨y, w⟩) w
3  normal     λz:p ∨ p.λw:q.case z of inl x ⇒ ⟨x, w⟩ | inr y ⇒ ⟨y, w⟩
```

## 正規化

::: theorem thm:cuho-normalization (Normalization of proofs) {lean="none: this library has only part 1 on strong normalization without the disjunction, not a normal form for every proof term"}
1. $\vee$ のないフラグメントでは、すべての証明項が強く正規化されています。つまり、そこからの無限のステップのシーケンスは存在しません。
2. すべての証明項には正規形があります。つまり、そこからのステップのシーケンスの一部は正規項 [@prawitz1965] で終わります。
:::

パート 1 を証明し、プラヴィッツからパート 2 を取り上げます。

::: proof
パート 1 は、@exr:stlc-products の製品と $\bot$ の 2 つの変更を使用した、Tait の @thm:stlc-strong-normalization の証明です。 $\mathrm{Red}_\bot = \mathrm{SN}$ をアトムと同様に、抽象化、ペア、アボートではない場合、項を *中立* と呼びます。 $A \to B$ および $A \wedge B$ の CR1 から CR3 の証明は、以前と同様に実行されます。 CR3 の場合、アプリケーション $M N$ またはニュートラル $M$ の投影 $\operatorname{fst} M$ にはルートにステップがありません。理由は、先頭の導入や打ち切りだけでは根元が迂回してしまうからです。変数は中立であり、以前と同様に還元可能です。 ${\bot}\mathrm{E}$ の場合を @thm:stlc-tait に追加する必要があります。$M = \operatorname{abort}_A P$ と $\Gamma \vdash P : \bot$ の場合、帰納法仮説により $P[\vec{x} := \vec{N}] \in \mathrm{Red}_\bot = \mathrm{SN}$、@lem:cuho-abort から $M[\vec{x} := \vec{N}] \in \mathrm{Red}_A$ が得られます。この場合、すべての項は簡約可能であり、SN では CR1 によって簡約可能です。

パート 2 は、直観主義的な自然演繹のためのプラヴィッツの正規化定理で、これには通勤変換が含まれます。プラヴィッツは、チューリングの @thm:stlc-weak-normalization の証明のように、各段階で最大次数の迂回路を削除します。通勤コンバージョンをカウントするために、単一の式 [@prawitz1965] の代わりに、セグメントと呼ばれる ${\vee}\mathrm{E}$ の結論の連鎖を測定します。
:::

::: lemma lem:cuho-abort (正規化項の中止は還元可能です)
$\vee$ のないフラグメントでは、$P \in \mathrm{SN}$ のタイプが $\bot$ の場合、すべての式 $A$ に対して $\operatorname{abort}_A P \in \mathrm{Red}_A$ になります。
:::

::: proof
$A$ の誘導により。 $\operatorname{abort}_A P$ の 1 段階の削減は、$P \to P'$ の場合は $\operatorname{abort}_A P'$、または $P = \operatorname{abort}_\bot Q$ の場合は $\operatorname{abort}_A Q$ となり、ルートでの種類の $\bot$ の迂回になります。どちらの場合も、$\nu(Q) \le \nu(P)$ および $Q$ は $P$ より小さいため、新しい用語 $P'$ または $Q$ には、最初の $\nu$、次にサイズの順で小さいペア $(\nu, |\cdot|)$ が含まれます。

$A$ が原子または $\bot$ の場合は、$\operatorname{abort}_A P \in \mathrm{SN}$ を表示する必要があります。 $P$ のペアの帰納法により、各 1 ステップのリダクションは SN にあるため、$\operatorname{abort}_A P$ は SN にあります。

$A = B \to C$ の場合は、$N \in \mathrm{Red}_B$ にします。このアプリケーションは中立であるため、$C$ の CR3 によって $(\operatorname{abort}_A P) N \in \mathrm{Red}_C$ を示します。ここでは CR1 による $N \in \mathrm{SN}$ を使用し、$\nu(N)$ と $P$ のペアに誘導を使用します。そのワンステップリダクションには 2 種類があります。根元の迂回路の縮小$\operatorname{abort}_C P$は型の帰納仮説により$\mathrm{Red}_C$となる。 $(\operatorname{abort}_A P') N$、$(\operatorname{abort}_A Q) N$、および $(\operatorname{abort}_A P) N'$ という用語は、$\nu(N)$ と $P$ のペアの帰納により、$\mathrm{Red}_C$ に含まれます ($N'$ の場合は CR2)。 $A = B \wedge C$ の場合、同じ引数が $\operatorname{fst} (\operatorname{abort}_A P)$ と $\operatorname{snd} (\operatorname{abort}_A P)$ に適用されます。
:::

::: lean lem:cuho-abort
:::

通勤変換が定理の分裂の理由です。強力な正規化も彼らには当てはまりますが、証明には第 2 章で説明されている Tait の方法以上のものが必要です。 $A \vee B$の還元可能な項は、それらを分解する格項を通じて定義されなければならず、ジラールは[@girard1989]という形式で証明を与えている。

## 通常項の形

*spine* に対して $S$ を書き込みます。これは、ケースでもアボートでもない消去のリストを持つ変数です。
$$ S ::= x \mid S N \mid \operatorname{fst} S \mid \operatorname{snd} S. $$
$S = x\,E_1 \cdots E_k$ では、変数 $x$ は脊椎の *頭* です。

::: lemma lem:cuho-normal-shape (正規項の形)
すべての通常の証明項はいずれかの形式になります
$$ N ::= \lambda x{:}A.N \mid \langle N, N \rangle \mid \operatorname{inl}_B N \mid \operatorname{inr}_A N \mid S \mid \operatorname{abort}_A S \mid \operatorname{case} S \operatorname{of} \operatorname{inl} x \Rightarrow N \mid \operatorname{inr} y \Rightarrow N, $$
ここで、スパインの引数 $N$ も正常です。
:::

::: proof
通常項 $M$ の帰納法により。 $M$ が変数または導入の場合、いずれかの形式があり、その部分は正常です。 $M$ が消去法である場合、その主要部分 $P$ は正常です。 $M$ は第 1 種の迂回になるため、これは導入ではありません (入力された用語は別の接続詞の導入を排除できません)。 $M$ は第 2 種または第 3 種の迂回路になるため、これは中止でも事件でもありません。したがって、帰納法仮説によると、$P$ は脊椎であり、$M$ はより長い脊椎、つまり $\operatorname{abort}_A P$、または $P$ のケースです。
:::

::: lean lem:cuho-normal-shape
:::

## 部分式のプロパティ

::: theorem thm:cuho-subformula (部分式のプロパティ)
$\Gamma \vdash N : A$ を $N$ と通常にします。したがって、$N$ の各部分項のタイプは、それが発生するコンテキストでは、$A$ の部分式または $\Gamma$ の式の部分式になります。特に、$A$ の正規導出における各式は、$A$ またはオープン仮定の部分式です。
:::

::: lean thm:cuho-subformula
:::

したがって、正規項には **部分式プロパティ** があります。つまり、正規導出では、結論または未解決の仮定の一部ではない式は使用されません。 [[subformula|subformulas]] は F2 のものです。セット $\operatorname{Sub}(A)$ には $A$ が含まれ、$A$ が $B \wedge C$、$B \vee C$、または $B \to C$ の場合、セット $\operatorname{Sub}(B)$ および $\operatorname{Sub}(C)$ が含まれます。

::: proof
まず、$\Gamma \vdash S : B$ を持つ脊椎 $S$ について、$B$ が $S$ の頭のタイプの部分式であることを証明します。これは、$S$ の帰納法によるものです。$S N$ のタイプは、$S$ のタイプの右側であり、$\operatorname{fst} S$ または $\operatorname{snd} S$ のタイプは、$S$ のタイプの半分です。

ここで、@lem:cuho-normal-shape の形式を使用して、$N$ に対する帰納法によって定理を証明します。 $N = \lambda x{:}B.N_1$ と $A = B \to C$ の場合、$N_1$ の型は、帰納法仮説により、$C$、$B$、または $\Gamma$ の部分式であり、$B$ と $C$ は $A$ の部分式です。ペアとインジェクションは同じです。 $N$ がスパイン $x\,E_1 \cdots E_k$ の場合、ヘッドのタイプは $\Gamma(x)$ で、各プレフィックス $x\,E_1 \cdots E_i$ にはそのタイプとして $\Gamma(x)$ の部分式があります。 $E_i$ の引数 $N_i$ は、その前のプレフィックスの型 $D \to D'$ の左側の $D$ を型として持ちます。帰納仮説によれば、$N_i$ の型は $D$ または $\Gamma$ の部分式であり、$D$ は $\Gamma(x)$ の部分式です。 $N = \operatorname{abort}_A S$の場合、$S$の型は脊椎の場合の$\Gamma$の部分式となり、$N$の型は$A$そのものとなります。 $N = \operatorname{case} S \operatorname{of} \operatorname{inl} x \Rightarrow N_1 \mid \operatorname{inr} y \Rightarrow N_2$ の場合、$S$ は、$\Gamma$ の式の $\operatorname{Sub}$ でタイプ $B \vee C$ を持ちます。 $N_1$ の型は、帰納法仮説による $A$、$B$、または $\Gamma$ の部分式であり、$B$ は $B \vee C$ の部分式です。 $N_2$も同様です。
:::

証明では、通常の用語の形状を 1 か所で使用します。脊椎の場合、タイプは結論からではなく、頭から来ます。 @fig:cuho-detour の導出は、このプロパティが第 1 種の迂回による導出に失敗していることを示しています。$q \wedge p$ は $p \wedge q \to q$ の部分式ではありませんが、$p$ と $q$ は部分式です。

## 一貫性と論理和特性

::: proposition prop:cuho-consistency (一貫性)
$\bot$ のクローズドプルーフタームはありません。したがって、$\nvdash_{\mathrm{i}} \bot$: 直観的なロジックは一貫しています。
:::

::: proof
$\vdash M : \bot$ にしましょう。 @thm:cuho-normalization により、$M$ は正規形 $N$、$\vdash N : \bot$ になります。 @lem:cuho-normal-shape によって、$N$ は、序論、脊椎、脊椎の中断、または脊椎に関するケースです。タイプ $\bot$ を持つ紹介は存在しないため、これは紹介ではありません。他の 3 つの形式では、$N$ は、$S$、$\operatorname{abort}_\bot S$、または $\lambda$ または $N$ のブランチ内にないスパイン $S$ の $S$ のケースです。 $S$ のヘッドは変数であり、$S$ は $N$ のどのバインダーにも属さないため、$N$ ではヘッドはフリーになります。したがって、$N$ は閉じられていません。これは矛盾しています。
:::

::: lean prop:cuho-consistency
:::

::: proposition prop:cuho-disjunction (論理和プロパティ)
$\vdash_{\mathrm{i}} A \vee B$ の場合は、$\vdash_{\mathrm{i}} A$ または $\vdash_{\mathrm{i}} B$。
:::

::: proof
$A \vee B$ の閉じた項とその正規形 $N$ を考えます。最後の証明と同様に、$N$ は自由変数を持つため、スパイン、アボート、またはケースではありません。したがって、$N$ は、タイプ $A \vee B$、つまり、$\vdash N_1 : A$ を備えた $\operatorname{inl}_B N_1$、または $\vdash N_2 : B$ を備えた $\operatorname{inr}_A N_2$ の導入です。最初のケースでは @thm:cuho-curry-howard、$\vdash_{\mathrm{i}} A$、2 番目のケースでは $\vdash_{\mathrm{i}} B$ によって表されます。
:::

::: lean prop:cuho-disjunction
:::

**分離プロパティ** は、$\vee$ が true になるという BHK の読み取りです。$A \vee B$ の証明はどちらの側が成り立つかを示し、証明の標準形式はどちらを示すかを示します。古典論理にはそれがありません。古典的には $\vdash p \vee \neg p$ ですが、$p$ も $\neg p$ も、1 つの評価の下ではそれぞれが偽であるため、導出できません。

この証明では、$A \vee B$ の閉じた証明のどちら側が成立するかを見つけ、それを正規化し、最も外側のコンストラクターを調べる方法も提供されます。

::: check chk:cuho-normalization
1. $\operatorname{snd} (\operatorname{abort}_{p \wedge q} f)$ はどのような迂回路であり、その削減は何ですか?
2. $\lambda a{:}p.\lambda b{:}q.(\lambda x{:}p \wedge q.\langle \operatorname{snd} x, \operatorname{fst} x \rangle) \langle a, b \rangle$を正規化し、各ステップの種類を与えます。
3. $\lambda x{:}p \vee q.\operatorname{case} x \operatorname{of} \operatorname{inl} y \Rightarrow \operatorname{inr}_q y \mid \operatorname{inr} z \Rightarrow \operatorname{inl}_p z$ という言葉は普通ですか? $x : p \vee p$ というコンテキスト内の $\operatorname{case} x \operatorname{of} \operatorname{inl} y \Rightarrow y \mid \operatorname{inr} z \Rightarrow z$ は正常ですか?
:::
