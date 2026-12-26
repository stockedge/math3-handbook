---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:cuho-correspondence
1. $\lambda x_1{:}p.\lambda x_2{:}q.x_1$、タイプ $p \to q \to p$。
2. 派生はありません。 $f(f x)$ では、ルール ${\to}\mathrm{E}$ により $f x$ にタイプ $q$ が与えられますが、外側の $f$ にはタイプ $p$ の引数が必要です。プログラムには`(→E) f needs p, but f x has type q`と書かれています。
3. $\lambda x{:}p.\lambda y{:}p.\lambda z{:}p.x$ の 3 項と、本体が $y$ または $z$ の場合と同じです。このタイプのリデックスを持たないクローズタームは、タイプ $p$ の変数は適用できないため、タイプ $p$ の変数の周りの 3 つの $\lambda$ です。また、3 つの導出もあります。1 つの仮定 $p$ の上に 3 つのルール ${\to}\mathrm{I}$ があり、3 つのルールの 1 つが適用されます。
:::

::: answer chk:cuho-connectives
1. $\lambda x_1{:}p \wedge q.\operatorname{fst} x_1$。
2. $\lambda h{:}p \vee q \to r.\langle \lambda x{:}p.h(\operatorname{inl}_q x), \lambda y{:}q.h(\operatorname{inr}_p y) \rangle$。
3. 左側の ${\vee}\mathrm{I}$ は `Or.inl`、${\bot}\mathrm{E}$ は `False.elim`。 `h.1` という用語は、左側の ${\wedge}\mathrm{E}$ です。
:::

::: answer chk:cuho-normalization
1. これは $\bot$ のような迂回路です。$\operatorname{snd}$ の除去には主要な部分として中止が含まれます。その還元率は$\operatorname{abort}_q f$です。
2. 3 つのステップ。種類 $\to$ のステップは $\lambda a{:}p.\lambda b{:}q.\langle \operatorname{snd} \langle a, b \rangle, \operatorname{fst} \langle a, b \rangle \rangle$ を与え、種類 $\wedge$ の 2 つのステップは正規形 $\lambda a{:}p.\lambda b{:}q.\langle b, a \rangle$ を与えます。
3. どちらの用語も正常です。それぞれにおいて、唯一の消去はケースであり、その主な部分は変数 $x$ であり、導入、中止、またはケースではありません。
:::

::: answer chk:cuho-inhabitation
1. 目標 $(p \to q \to r) \to q \to p \to r$ は、$x_1 : p \to q \to r$、$x_2 : q$、$x_3 : p$ の 3 つの $\lambda$ を与えます。ゴール $r$ の場合、$x_1$ のみが $r$ で終わるパスを持ち、パスは $p$ と $q$ の引数 ($x_3$ と $x_2$) を要求します。用語は$\lambda x_1{:}p \to q \to r.\lambda x_2{:}q.\lambda x_3{:}p.x_1 x_3 x_2$です。
2. 4つの道があります。空のパスは $p \wedge (q \to r)$ で終了し、パス $\operatorname{fst}$ は $p$ で終了し、パス $\operatorname{snd}$ は $q \to r$ で終了し、アプリケーションが続くパス $\operatorname{snd}$ は $r$ で終了します。最後のものだけが、$q$ 型の引数を要求します。
3. 目標は変数 $q$ です。 $(p \to q) \to p$ のパスは $(p \to q) \to p$ と $p$ で終わり、$p$ のパスは $p$ で終わります。 $q$ または $\bot$ で終了するパスがないため、@alg:cuho-inhabit のステップ 5 では何も見つかりません。
:::

::: answer chk:cuho-kripke
1. $w_1$ は $p$ を強制法し、両方のワールドの上にあるため、$\neg p$ を強制法するワールドはありません。したがって、両方の世界では $\neg\neg p$ が強制法され、両方とも $p \to \neg\neg p$ が強制法されます。
2. $w_0 \leq w_1$ を $V(w_0) = \{p\}$ および $V(w_1) = \{p, q\}$ と組み合わせます。 $w_1$ が $q$ を強制法するため、$\neg q$ を強制法するワールドはありません。したがって、両方のワールドで $\neg q \to \neg p$ が強制法されます。ただし、$w_0$ は $q$ ではなく $p$ を強制法するため、$w_0 \nVdash p \to q$ になります。したがって、$w_0$ は式を強制法しません。
3. 1 つの世界を持つモデルでは、強制法は世界の評価の下で真実であり、古典的なトートロジーはあらゆる評価の下で真です。
:::

::: answer chk:cuho-classical
1. $\neg(\neg(\neg\neg p \to \neg\neg q) \wedge \neg\neg\neg r)$。
2. $\lambda k{:}\neg\neg\bot.k(\lambda x{:}\bot.x)$と$\lambda k{:}\neg\neg\neg p.\lambda c{:}p.k(\lambda j{:}\neg p.j c)$。
3. いいえ。`#print axioms t` は、`t` がいかなる公理にも依存しないことを出力します。この用語は、Leanの名前を持つ @sec:cuho-bhk の用語です。
:::

## 演習

::: solution exr:cuho-term-of-derivation
1. $\lambda x_1{:}p \to q.\lambda x_2{:}p \wedge r.\langle x_1(\operatorname{fst} x_2), \operatorname{snd} x_2 \rangle$、タイプ $(p \to q) \to p \wedge r \to q \wedge r$。
2. $\lambda x_1{:}p \vee q.\operatorname{case} x_1 \operatorname{of} \operatorname{inl} x_2 \Rightarrow \operatorname{inr}_q x_2 \mid \operatorname{inr} x_3 \Rightarrow \operatorname{inl}_p x_3$、タイプ $p \vee q \to q \vee p$。
3. $\lambda x_1{:}\neg(p \vee \neg p).x_1(\operatorname{inr}_p(\lambda x_2{:}p.x_1(\operatorname{inl}_{\neg p} x_2)))$、タイプ $\neg\neg(p \vee \neg p)$。
:::

::: solution exr:cuho-derivation-of-term
`cuho -derive` は、名前の後に各ルールの結論を付けて派生を出力し、そのさらに一歩先の前提を次のように出力します。

```text
→I 1  (p → q → r) → q → p → r
  →I 2  q → p → r
    →I 3  p → r
      →E  r
        →E  q → r
          [1]  p → q → r
          [3]  p
        [2]  q
```

```text
→I 1  (p → q) → p → q
  →I 2  p → q
    →E  q
      →E  p → q
        →I 3  (p → q) → p → q
          →I 4  p → q
            →E  q
              [3]  p → q
              [4]  p
        [1]  p → q
      →E  p
        →I 5  p → p
          [5]  p
        [2]  p
```

2 番目の派生には、各 Redex に 1 つずつ、計 2 つの迂回があります。ルール ${\to}\mathrm{I}^{3}$ は、結論 $p \to q$ を持つ上位 ${\to}\mathrm{E}$ の大前提であり、結論 $p$ を持つ ${\to}\mathrm{E}$ の大前提である ${\to}\mathrm{I}^{5}$ です。 `cuho -normalize` は最初の迂回を削除し、新しい迂回 $(\lambda b{:}p.f b)((\lambda c{:}p.c) a)$ を作成し、合計で $\to$ のような 3 つのステップが必要になります。通常の形式は$\lambda f{:}p \to q.\lambda a{:}p.f a$です。
:::

::: solution exr:cuho-three-p
1. $\lambda x{:}p.\lambda y{:}p.x$と$\lambda x{:}p.\lambda y{:}p.y$。 @chk:cuho-correspondence と同様、このタイプの閉じた正規項は変数の周りの 2 つの $\lambda$ です。したがって、正規導出は 2 つあります。つまり、$p$ という仮定は、下位のルール ${\to}\mathrm{I}$ または上位のルールによって除外されます。
2. $\lambda f{:}p \to p.\lambda x{:}p.f^n x$、$f$ の $n$ アプリケーション、および $\lambda f{:}p \to p.f$ という用語はクローズドで正常であり、すべて異なります。 @lem:stlc-closed-normal では、$o$ の代わりに基本タイプ $p$ を使用すると、これらはすべて、タイプの閉じた正規項になります。したがって、$(p \to p) \to p \to p$ には、教会数字ごとに 1 つずつ、無限に多くの正規証明があります。
:::

::: solution exr:cuho-de-morgan
1. 3つの用語は次のとおりです
$$ \lambda k{:}\neg(p \vee q).\langle \lambda x{:}p.k(\operatorname{inl}_q x), \lambda y{:}q.k(\operatorname{inr}_p y) \rangle, $$
$$ \lambda h{:}\neg p \wedge \neg q.\lambda d{:}p \vee q.\operatorname{case} d \operatorname{of} \operatorname{inl} x \Rightarrow \operatorname{fst} h\,x \mid \operatorname{inr} y \Rightarrow \operatorname{snd} h\,y, $$
$$ \lambda d{:}\neg p \vee \neg q.\lambda c{:}p \wedge q.\operatorname{case} d \operatorname{of} \operatorname{inl} x \Rightarrow x(\operatorname{fst} c) \mid \operatorname{inr} y \Rightarrow y(\operatorname{snd} c). $$
2. $V(w_0) = \emptyset$ を持つルート $w_0$ と、その上の $V(w_1) = \{p\}$ と $V(w_2) = \{q\}$ を持つ 2 つのワールド $w_1$ と $w_2$ を取得します。 $p \wedge q$ を強制法する世界はないため、すべての世界が $\neg(p \wedge q)$ を強制法します。ワールド $w_0$ は、$w_1$ のために $\neg p$ を強制法しません。また、$w_2$ のために $\neg q$ を強制法しません。したがって、$w_0 \nVdash \neg p \vee \neg q$ および $w_0$ は、その意味を強制法しません。 `cuho -kripke` はこのモデルを印刷します。
:::

::: solution exr:cuho-remove-detour
1. $M$ のタイプは $q \vee (p \to p)$ です。 `cuho -derive` は導出を出力します。

```text
→E  q ∨ (p → p)
  →I 1  ((p → p) ∨ q → q ∨ (p → p)) → q ∨ (p → p)
    →E  q ∨ (p → p)
      [1]  (p → p) ∨ q → q ∨ (p → p)
      ∨I1  (p → p) ∨ q
        →I 2  p → p
          [2]  p
  →I 3  (p → p) ∨ q → q ∨ (p → p)
    ∨E 4,5  q ∨ (p → p)
      [3]  (p → p) ∨ q
      ∨I2  q ∨ (p → p)
        [4]  p → p
      ∨I1  q ∨ (p → p)
        [5]  q
```

2. トレースには 3 つのステップがあります。

```text
0  → detour   (λf:(p → p) ∨ q → q ∨ (p → p).f (inl[q] (λy:p.y))) (λs:(p → p) ∨ q.case s of inl u ⇒ inr[q] u | inr v ⇒ inl[p → p] v)
1  → detour   (λs:(p → p) ∨ q.case s of inl u ⇒ inr[q] u | inr v ⇒ inl[p → p] v) (inl[q] (λy:p.y))
2  ∨ detour   case inl[q] (λy:p.y) of inl u ⇒ inr[q] u | inr v ⇒ inl[p → p] v
3  normal     inr[q] (λy:p.y)
```

最初のステップでは、関数の導出である下位の ${\to}\mathrm{I}^{3}$ を仮定 $[1]$ の代わりに置きます。 2 番目のステップでは、$(p \to p) \vee q$ の導出 ${\vee}\mathrm{I1}$ を仮定 $[3]$ の代わりに置き、ルール ${\vee}\mathrm{E}$ は大前提として導入されます。 3 番目のステップでは左分岐が行われ、$[4]$ の代わりに $p \to p$ が導出されます。通常の導出は、仮定 $[2]$ $p$、その下の ${\to}\mathrm{I}^{2}$ とその結論 $p \to p$、その下の ${\vee}\mathrm{I2}$ とその結論 $q \vee (p \to p)$ です。
3. 標準形 $\operatorname{inr}_q(\lambda y{:}p.y)$ は、右辺 $p \to p$ を証明します。
:::

::: solution exr:cuho-search-by-hand
`cuho -inhabit` のツリーは次のとおりです。

```text
⊢ ((p → q) → r) → q → r   λx1
  (p → q) → r ⊢ q → r   λx2
    (p → q) → r, q ⊢ r   try x1: x1 (λx3:p.x2)
      (p → q) → r, q ⊢ p → q   λx3
        (p → q) → r, p, q ⊢ q   try x2: x2
term: λx1:(p → q) → r.λx2:q.x1 (λx3:p.x2)
```

```text
⊢ ¬¬(¬¬p → p)   λx1
  ¬(¬¬p → p) ⊢ ⊥   try x1: x1 (λx2:¬¬p.abort[p] (x2 (λx3:p.x1 (λx4:¬¬p.x3))))
    ¬(¬¬p → p) ⊢ ¬¬p → p   λx2
      ¬(¬¬p → p), ¬¬p ⊢ p   try x2: abort[p] (x2 (λx3:p.x1 (λx4:¬¬p.x3)))
        ¬(¬¬p → p), ¬¬p ⊢ ¬p   λx3
          p, ¬(¬¬p → p), ¬¬p ⊢ ⊥   try x2, then x1: x1 (λx4:¬¬p.x3)
            p, ¬(¬¬p → p), ¬¬p ⊢ ¬p   λx4: fail
              p, ¬(¬¬p → p), ¬¬p ⊢ ⊥   repeats a goal above: fail
            p, ¬(¬¬p → p), ¬¬p ⊢ ¬¬p → p   λx4
              p, ¬(¬¬p → p), ¬¬p ⊢ p   try x4, then x3: x3
                p, ¬(¬¬p → p), ¬¬p ⊢ ¬p   λx5: fail
                  p, ¬(¬¬p → p), ¬¬p ⊢ ⊥   repeats a goal above: fail
term: λx1:¬(¬¬p → p).x1 (λx2:¬¬p.abort[p] (x2 (λx3:p.x1 (λx4:¬¬p.x3))))
```

2 番目のツリーでは、目標 $p, \neg(\neg\neg p \to p), \neg\neg p \vdash \bot$ は $x_1$ によって達成されます。検索では最初に $x_2 : \neg\neg p$ が試行され、$\neg p$ が要求されます。そのゴールは $p$ に対して $\lambda$ を与えますが、$p$ がすでにセット内にあるため、新しいゴールはその上のゴールと同じであるため、ステップ 2 で失敗します。同じことがさらに下で起こり、検索ではゴール $p$ に対して $x_4 : \neg\neg p$ が試行され、$\neg p$ が要求されます。これらが唯一の失敗です。この用語は次のようになります。 $x_1$ が $\neg\neg p \to p$ に反論しましょう。 $p$ の証明 $x_3$ は、$\neg\neg p \to p$ の証明 $\lambda x_4.x_3$ を与えます。これは、$x_1$ と矛盾します。したがって、$\neg p$が成り立ちます。次に、$x_2 : \neg\neg p$ から $\bot$ を取得し、アボートによって $p$ を取得します。これは $\neg\neg p \to p$ を証明し、再び $x_1$ と矛盾します。
:::

::: solution exr:cuho-kripke-refute
最初の 3 つでは、$V(w_0) = \emptyset$ を含むルート $w_0$ と、その上の 2 つのワールド、$V(w_1) = \{p\}$ を含む $w_1$ および $V(w_2) = \{q\}$ を含む $w_2$ を取得します。いずれの場合も、$w_0$ は式を強制法しません。

1. $w_0 \nVdash p \to q$ ($w_1$ は $q$ ではなく $p$ を強制法するため)、および $w_0 \nVdash q \to p$ ($w_2$ のため)。
2. $p \wedge q$ を強制法する世界はないため、すべての世界が $(p \wedge q) \to r$ を強制法します。パート 1 と同様に、$w_1$ により $w_0 \nVdash p \to r$、$w_2$ により $w_0 \nVdash q \to r$ となります。
3. 各ワールドにはその上に $w_1$ または $w_2$ があるため、$\neg(p \vee q)$ および $w_0 \Vdash \neg\neg(p \vee q)$ を強制法するワールドはありません。ただし、$w_2 \Vdash \neg p$ なので $w_0 \nVdash \neg\neg p$、$w_1 \Vdash \neg q$ なので $w_0 \nVdash \neg\neg q$ になります。
4. $w_0$ とその上の 2 つの世界、$w_1$ と $V(w_1) = \{p\}$、および $w_2$ と $V(w_2) = \emptyset$ を考えてみましょう。ワールド $w_2$ は $\neg p$ を強制法するため、$w_0$ と $w_2$ は $\neg\neg p$ を強制法しません。また、$\neg\neg p$ を強制法する唯一のワールドは $w_1$ であり、$p$ を強制法します。ということで$w_0 \Vdash \neg\neg p \to p$。ただし、$w_1$ のため、$w_0 \nVdash p$、および $w_0 \nVdash \neg p$ になります。

`cuho -kripke` はこれらのモデルを印刷します。
:::

::: solution exr:cuho-disjunction-use
1. $\vdash_{\mathrm{i}} (p \to q) \vee (q \to p)$ の場合は、$\vdash_{\mathrm{i}} p \to q$ または $\vdash_{\mathrm{i}} q \to p$ by @prop:cuho-disjunction。直観主義的な導出は古典的な導出なので、2 つのうち 1 つはトートロジーになります。ただし、$p$ が true で $q$ が false の場合、$p \to q$ は false となり、その他の場合は、$q \to p$ が false になります。同様に、$p$ が true の場合は $\neg p$ が false、$p$ が false の場合は $\neg\neg p$ が false となるため、$\nvdash_{\mathrm{i}} \neg p \vee \neg\neg p$ となります。
2. いいえ。式は論理和ではないため、論理和プロパティはそれについて何も示しません。パースの法則と $\neg\neg p \to p$ には、@sec:cuho-inhabitation またはクリプキ モデル (@sec:cuho-kripke の 2 つの世界を持つモデルなど) の検索が必要です。
:::

::: solution exr:cuho-twenty
1. $(\neg q \to \neg p) \to p \to q$ のモデルは、@chk:cuho-kripke のモデル (パート 2) です。$((p \to q) \to q) \to (q \to p) \to p$ のモデルには、$w_0 \leq w_1$ があり、$V(w_0) = \emptyset$ と $V(w_1) = \{p\}$ があります。 $q$ を強制法するワールドはないため、どちらのワールドも $q \to p$ を強制法します。 $w_1$ は $q$ ではなく $p$ を強制法するため、$p \to q$ を強制法するワールドはありません。したがって、両方のワールドで $(p \to q) \to q$ が強制法されます。しかし、$w_0 \nVdash p$。
2. $\lambda x_1{:}\neg\neg\neg p.\lambda x_2{:}p.x_1(\lambda x_3{:}\neg p.x_3 x_2)$ では、アプリケーション $x_3 x_2$ のタイプは $\bot$ であるため、その $\lambda x_3{:}\neg p.x_3 x_2 : \neg\neg p$ および $x_1$ のタイプは $\bot$ になります。 2 つの $\lambda$ は $\neg\neg\neg p \to \neg p$ になります。期間中
$$ \lambda x_1{:}\neg\neg p \to \neg\neg q.\lambda x_2{:}\neg(p \to q).x_2(\lambda x_3{:}p.\operatorname{abort}_q(x_1(\lambda x_4{:}\neg p.x_4 x_3)(\lambda x_4{:}q.x_2(\lambda x_5{:}p.x_4)))), $$
用語 $\lambda x_4{:}\neg p.x_4 x_3$ の型は $\neg\neg p$ であるため、その $x_1$ の型は $\neg\neg q$ になります。 $\lambda x_5{:}p.x_4$ という用語のタイプは $p \to q$ であるため、$\lambda x_4{:}q.x_2(\lambda x_5{:}p.x_4)$ のタイプは $\neg q$ になります。 2 つのアプリケーションは $\bot$ タイプで、中止は $q$ を与え、$\lambda x_3$ は $p \to q$ を与え、これに $x_2$ が適用されます。
3. `cuho -inhabit` が見つけました
$$ \lambda x_1{:}\neg((\neg p \to p) \to p).x_1(\lambda x_2{:}\neg p \to p.x_2(\lambda x_3{:}p.x_1(\lambda x_4{:}\neg p \to p.x_3))). $$
$(\neg p \to p) \to p$ が反駁されるという $x_1$ の仮定の下では、$p$ の証明 $x_3$ は式の証明 $\lambda x_4.x_3$ を与え、したがって矛盾になります。したがって、$\neg p$ が成り立ち、$x_2$ はそれを $p$ に変換します。
:::

::: solution exr:cuho-lean-terms
```lean
theorem syl' (p q r : Prop) : (p → q) ∧ (q → r) → p → r := fun h a => h.2 (h.1 a)
theorem orSwap (p q : Prop) : p ∨ q → q ∨ p := fun h => h.elim Or.inr Or.inl
theorem deMorgan1 (p q : Prop) : ¬(p ∨ q) → ¬p ∧ ¬q :=
  fun k => ⟨fun a => k (Or.inl a), fun b => k (Or.inr b)⟩
theorem deMorgan2 (p q : Prop) : ¬p ∨ ¬q → ¬(p ∧ q) :=
  fun d c => d.elim (fun n => n c.1) (fun n => n c.2)
theorem efq (p q : Prop) : p → ¬p → q := fun a n => absurd a n
theorem dne (p : Prop) : ¬¬p → p := fun h => Classical.byContradiction h
#print axioms syl'
#print axioms orSwap
#print axioms deMorgan1
#print axioms deMorgan2
#print axioms efq
#print axioms dne
```

`#print axioms` は、最初の 5 つは公理に依存しないことを出力します。 `dne` の場合、`[propext, Classical.choice, Quot.sound]` が出力されます。 `Classical.byContradiction` の証明は、@sec:cuho-classical が言うように、Leanが `Classical.choice` から証明する除外中音を使用します。いくつかの公理が必要です。検索と 2 つの世界を持つモデルが示すように、タイプ $\neg\neg p \to p$ には、この章の λ 計算に閉じた項がありません。
:::

::: solution exr:cuho-negative-compute
1. $(p \wedge \neg q)^{\mathrm{N}} = \neg\neg p \wedge \neg\neg\neg q$、$(\neg\neg p \to p)^{\mathrm{N}} = \neg\neg\neg\neg p \to \neg\neg p$、$(p \vee \neg p)^{\mathrm{N}} = \neg(\neg\neg\neg p \wedge \neg\neg\neg\neg p)$。
2. $\lambda x_1{:}\neg\neg\neg\neg p.\lambda x_2{:}\neg p.x_1(\lambda x_3{:}\neg\neg p.x_3 x_2)$。ここでは $x_3 x_2 : \bot$ なので、$x_1$ の引数の型は $\neg\neg\neg p$ になります。
3. 2 つの $\lambda$ の後の目標は $\bot$、$x_1 : \neg\neg\neg\neg p$ と $x_2 : \neg p$ です。検索では最初に最新の変数が試行され、$x_2$ には $p$ を要求する $\bot$ へのパスがあります。ゴール $p$ の場合、$x_2$ と $x_1$ のパスは $\bot$ で終わるため、検索は中止され、最初に $x_2$ が試行されます。 $x_2$ のパスは再び $p$ を要求しますが、この目標は繰り返され、失敗します。 $x_1$ のパスは $\neg\neg\neg p$ を要求し、そこで検索は成功します。つまり、$\lambda x_3$ が作成され、$x_3$ が適用され、$\neg p$ が要求され、$\lambda x_4$ が作成されます。 $x_4 : p$ を伴うゴール $\bot$ では、最初に $x_3 : \neg\neg p$ を試みますが、繰り返しのゴールで失敗し、次に引数 $x_4$ を伴う $x_2$ を試みます。用語は$\lambda x_1{:}\neg\neg\neg\neg p.\lambda x_2{:}\neg p.x_2(\operatorname{abort}_p(x_1(\lambda x_3{:}\neg\neg p.x_3(\lambda x_4{:}p.x_2 x_4))))$です。検索では最初に見つかった用語が返されるため、目標 $\bot$ に対して $x_1$ を試行することはありません。
:::

::: solution exr:cuho-stable-facts
1. $\lambda k{:}\neg\neg(C \wedge D).\lambda n{:}\neg C.k(\lambda x{:}C \wedge D.n(\operatorname{fst} x))$。
2. $\lambda k{:}\neg\neg(C \to D).\lambda c{:}C.\lambda n{:}\neg D.k(\lambda f{:}C \to D.n(f c))$。
3. $\lambda h{:}\neg\neg C \wedge \neg\neg D.\lambda n{:}\neg(C \wedge D).\operatorname{fst} h(\lambda c{:}C.\operatorname{snd} h(\lambda d{:}D.n \langle c, d \rangle))$。

各用語で、最も内側のアプリケーションのタイプは $\bot$ です。 $C = p$ および $D = q$ の場合、`TypeOf` は 3 つの用語をチェックします。
:::

::: solution exr:cuho-glue
1. $A$ の誘導により。変数 $\bot$、$\wedge$、$\vee$ の場合は、世界 $v$ のみを見るか、帰納法仮説に従います。 $A \to B$ の場合、$u \geq v \geq w$ 以降、$K$ のワールド $u \geq v$ はすべて $K_w$ にあり、それらは $u \geq v$ のワールド $K_w$ です。したがって、$\to$ の節は両方のモデルで同じ質問をし、帰納法仮説は $A$ と $B$ に同じ答えを返します。
2. @thm:cuho-kripke-complete によって、ワールド $w_1 \nVdash A$ を持つ有限モデルが存在し、パート 1 によって、モデル $K_{w_1}$ が有限になり、その中にルート $w_1$ と $w_1 \nVdash A$ が含まれます。こちらは$K_1$、$K_2$も同様です。 $K$ に $K_1$、$K_2$、$r$ の世界があり、順序が $K_1$ と $K_2$ で、各世界が $u$ の $r \leq u$ であるとします。これは半順序であり、$V(r)$ が空であるため、$V$ は単調になります。 $K$ の $r_1$ より上のワールドは $K_1$ のワールドなので、パート 1 では、$K$ の $r_1 \nVdash A$ になります。 $r \Vdash A$ の場合、$r_1 \Vdash A$ × @lem:cuho-persistence ですが、これは false です。つまり、$r \nVdash A$、同様に $r \nVdash B$、そして $r \nVdash A \vee B$ です。
3. @prop:cuho-kripke-sound により、すべてのモデルのすべてのワールドで導出可能な式が強制法されます。つまり、$\nvdash_{\mathrm{i}} A \vee B$。これは、@prop:cuho-disjunction を次の形式で証明します: $\vdash_{\mathrm{i}} A \vee B$ の場合、$\vdash_{\mathrm{i}} A$ または $\vdash_{\mathrm{i}} B$。
:::

::: solution exr:cuho-unravel
1. $T$ のシーケンスは、別個の世界のチェーン $w_0 < \dots < w_k$ であるため、$k < |W|$、および $T$ は有限です。 「の最初の部分である」という関係は部分順序です。シーケンスの下のシーケンスはチェーンを形成する最初の部分であり、$(w)$ は各シーケンスの最初の部分であるため、順序はルート $(w)$ を持つツリーになります。 $s$が$s'$の初期部分だとすると、$s$の最後のワールドは$\leq$、$s'$の最後のワールドとなるので、$T$のマップ$V$は単調になります。
2. $A$ の誘導により。 $s$ に最後の世界 $u$ を持たせます。 $\to$以外の場合はダイレクトとなります。 $u \Vdash A \to B$ を $K$ に設定し、$s' \geq s$ に $A$ を $T$ に強制法させます。 $s'$ の最後の世界 $u'$ は $\geq u$ であり、帰納法仮説により $A$ を強制法するため、$B$、$s' \Vdash B$ を強制法します。逆に、$s \Vdash A \to B$ を $T$ に設定し、$v \geq u$ に $A$ を $K$ に強制法させます。 $v = u$ の場合は、$s' = s$ を選択してください。それ以外の場合は $u < v$、$s'$ は $s$ の後に $v$ が続きます。どちらの場合も、$s' \geq s$ と $s'$ は帰納法仮説によって $A$ を強制法するため、$s' \Vdash B$ と $v \Vdash B$ になります。
3. $K$ の $w \nVdash A$ の場合、パート 2 により $T$ の $(w) \nVdash A$ となり、$T$ は有限木になります。
:::

::: solution exr:cuho-glivenko
1. $A$ の誘導により。唯一のワールド $v \geq w$ は $w$ であるため、$w \Vdash B$ が $\to$ の真理値表である $w \Vdash C$ を暗黙的に示す場合に限り、$w \Vdash B \to C$ が成立します。それ以外の場合は $\wedge$ と $\vee$ の真理値表であり、$\bot$ は偽です。
2. $w$ から開始し、現在の世界より厳密に上位にある世界がある限り、その世界に移動します。途中の世界は個別であるため、歩行は $|W|$ 未満のステップの後、$w$ を超える最大ワールドで停止します。
3. $\nvdash_{\mathrm{i}} \neg\neg A$ と仮定します。 @thm:cuho-kripke-complete によって、一部の有限モデルはワールド $w \nVdash \neg\neg A$ を持つため、一部の $v \geq w$ は $\neg A$ を強制法します。 $u$ を $v$ より上の最大世界とする。次に、永続性により $u \Vdash \neg A$、つまり $u \nVdash A$、パート 1 により、式 $A$ は評価 $V(u)$ の下では false になります。したがって、$A$ はトートロジーではありません。
4. $A = \neg\neg p \to p$ について、Glivenko は $\neg\neg(\neg\neg p \to p)$ を与え、翻訳は $\neg\neg\neg\neg p \to \neg\neg p$ です。 $A = p \vee \neg p$ について、Glivenko は $\neg\neg(p \vee \neg p)$ を与え、翻訳は $\neg(\neg\neg\neg p \wedge \neg\neg\neg\neg p)$ です。グリベンコは式全体の前に二重否定を 1 つ置き、翻訳では変数と論理和の部分に二重否定を置きます。一次論理の場合のみ変換が機能します。古典的な定理 $\forall x.(P x \vee \neg P x)$ の場合、公式 $\neg\neg \forall x.(P x \vee \neg P x)$ は直観的に導出できませんが、ゲーデルとゲンツェンの変換は $(\forall x.A)^{\mathrm{N}} = \forall x.A^{\mathrm{N}}$ に拡張されます。
:::

::: solution exr:cuho-linear
1. $w$ を世界とし、$w \nVdash p \to q$ と $w \nVdash q \to p$ を想定します。次に、一部の $v \geq w$ は $q$ ではなく $p$ を強制法し、一部の $u \geq w$ は $p$ ではなく $q$ を強制法します。順序は線形なので、$v \leq u$ または $u \leq v$ になります。 $v \leq u$ の場合、永続性により $u \Vdash p$ になりますが、これは false です。 $u \leq v$ の場合は $v \Vdash q$ ですが、これは false です。したがって、$w$ は 2 つの意味のうちの 1 つを強制法します。
2. $w \nVdash \neg p$ にしましょう。次に、一部の $v \geq w$ が $p$ を強制法します。各 $u \geq w$ について、モデルには $u$ と $v$ の上にワールド $t$ があり、永続性によって $t \Vdash p$ があるため、$u \nVdash \neg p$ になります。したがって、$w$ より上のワールドでは、$\neg p$ および $w \Vdash \neg\neg p$ を強制法することはできません。
3. 左側のモデルは線形なので、方向性があります。中央と右側のモデルは、上にある 2 つの世界に共通の世界がないため、線形ではなく方向性もありません。真ん中のモデルは$\neg p \vee \neg\neg p$を反論しているので、パート2までに指示することはできません。
:::

::: solution exr:cuho-howard1980
1. 各ルールでは、$x$ は個々の変数、$t$ は言語の用語です。
$$ \dfrac{\Gamma \vdash M : A}{\Gamma \vdash \lambda x.M : \forall x.A}\ {\forall}\mathrm{I} \qquad \dfrac{\Gamma \vdash M : \forall x.A}{\Gamma \vdash M t : A[x := t]}\ {\forall}\mathrm{E} $$
$$ \dfrac{\Gamma \vdash M : A[x := t]}{\Gamma \vdash \langle t, M \rangle : \exists x.A}\ {\exists}\mathrm{I} \qquad \dfrac{\Gamma \vdash M : \exists x.A \quad \Gamma, y : A \vdash N : C}{\Gamma \vdash \operatorname{let} \langle x, y \rangle = M \operatorname{in} N : C}\ {\exists}\mathrm{E} $$
${\forall}\mathrm{I}$ では、$\Gamma$ の式で $x$ は自由ではありません。 ${\exists}\mathrm{E}$ では、$C$ または $\Gamma$ の式では、$x$ は自由ではありません。これらが固有変数条件です。
2. 迂回は、$\forall$ 種類の $(\lambda x.M) t \to M[x := t]$、および $\exists$ 種類の $\operatorname{let} \langle x, y \rangle = \langle t, M \rangle \operatorname{in} N \to N[x := t][y := M]$ です。 $\operatorname{let}$ を削除すると、場合と同様に通勤型の変換が得られます。証明では補題を使用します: if $\Gamma \vdash M : A$, then $\Gamma[x := t] \vdash M[x := t] : A[x := t]$。ここで、$\Gamma[x := t]$ は、$\Gamma$ の各式の $x$ に対して $t$ を代入します。 $t$ を $x$ に代入した後も各ルールはルールのままであるため、導出の帰納法によって成立します。 $\forall$ の場合、$\Gamma$ では $x$ が空いていないため、${\forall}\mathrm{I}$ の前提 $\Gamma \vdash M : A$ と補題により $\Gamma \vdash M[x := t] : A[x := t]$ が得られます。 $\exists$ の場合、$\Gamma$ または $C$ では $x$ が空いていないため、$\Gamma, y : A \vdash N : C$ に適用される補題は $\Gamma, y : A[x := t] \vdash N[x := t] : C$ を与え、@prop:stlc-substitution と $\Gamma \vdash M : A[x := t]$ は $\Gamma \vdash N[x := t][y := M] : C$ を与えます。
3. $\forall x.A$の証明$M$は、項$t$を$A[x := t]$の証明とする関数であり、結果の型は引数によって変わります。これは依存関数のタイプであり、第 7 章の $\Pi$ 型です。$\exists x.A$ の証明 $\langle t, M \rangle$ は、2 番目の部分の型 $A[x := t]$ が最初の部分、第 7 章の $\Sigma$ 型に依存するペアです。Leanでは、`∀ x, A x` は $\Pi$ 型で、コンストラクター `Exists.intro` です。 `∃ x, A x` はそのようなペアをとります。
:::

::: solution exr:cuho-statman1979
オカレンス $\varphi$ の上にバインドされた変数の評価 $v$ の場合、$v(p)$ が true の場合は $\Delta_v$ に $t_p$ を、$v(p)$ が false の場合は $f_p$ を含めます。これらの変数には、$\varphi$ の自由変数が含まれます。 $\varphi$ の帰納法により、$\Gamma, \Delta_v \vdash_{\mathrm{i}} a_\varphi$ の場合に限り、$v$ の下で $\varphi$ が真であることを証明します。 $\varphi = \Phi$ の場合、$\Delta_v$ は空であり、これがクレームです。

$v$ で $\varphi$ が true の場合: 変数 $p$、$t_p \in \Delta_v$、および式 $t_p \to a_\varphi$ の場合、$a_\varphi$ が得られます。 $\neg p$は$f_p$と同じです。 $\psi \wedge \chi$ と $\psi \vee \chi$ については、帰納法仮説と場合の式を使用します。 $\forall p.\psi$ の場合、$v$ では $p$ が true、$p$ が false では $\psi$ が true となるため、帰納法仮説により $\Gamma, \Delta_v, t_p \vdash a_\psi$ および $\Gamma, \Delta_v, f_p \vdash a_\psi$ が得られます。すると、${\to}\mathrm{I}$ は $t_p \to a_\psi$ と $f_p \to a_\psi$ となり、その場合の式は $a_\varphi$ となります。 $\exists p.\psi$ の場合は、2 つのうち 1 つで十分です。

$\Gamma, \Delta_v \vdash a_\varphi$ の場合: @thm:cuho-normalization により、$a_\varphi$ の通常項があります。タイプはアトムであり、$\wedge$、$\vee$、または $\bot$ がないため、@lem:cuho-normal-shape によって用語はスパイン $x\,N_1 \cdots N_k$ となり、$x$ のタイプのパスは $a_\varphi$ で終わります。含意のパスは、含意またはその矢印の 1 つの右側で終了します。原子 $a_\varphi$ は、$\varphi$ の出現に対する $\Gamma$ の式の最後の原子のみであり、他の式では矢印の左側にのみ出現します。したがって、$x$ は $\varphi$ の式の 1 つであり、$N_i$ はその引数です。 $\varphi = p$ の場合、$N_1$ は $t_p$ の項です。 $\Gamma$ の末尾が $t_p$ の式はないため、$N_1$ の先頭は $\Delta_v$ にあり、$t_p \in \Delta_v$: $p$ は true になります。 $\neg p$のケースも同様です。 $\wedge$ および $\vee$ の場合、引数は $a_\psi$、$a_\chi$、またはその両方の項を与え、帰納法仮説が適用されます。 $\forall p.\psi$ の場合、引数のタイプは $t_p \to a_\psi$ および $f_p \to a_\psi$ です。新しい変数に適用すると、$\Gamma, \Delta_v, t_p \vdash a_\psi$ と $\Gamma, \Delta_v, f_p \vdash a_\psi$ が得られます。 $p$ は一度バインドされているため、$\Delta_v$ には $t_p$ も $f_p$ もありません。したがって、これらは、$v$ を拡張する 2 つの評価のセット $\Delta$ になります。帰納法仮説では、$\psi$ は両方の条件下で真であるため、$\varphi$ も真になります。 $\exists p.\psi$ の場合も引数が 1 つで同じです。

セット $\Gamma$ には、部分式の出現ごとに最大 2 つの式があり、それぞれに最大 5 つの原子が含まれます。したがって、式 $C_1 \to \dots \to C_m \to a_\Phi$ は、式 $C_i$ または $\Gamma$ と合わせて、$\Phi$ のサイズと線形のサイズになります。この式は、$\Phi$ が true の場合にのみ有効となります。定量化された各ブール式は、バインドされた変数の名前を変更し、$\neg$ を内側に移動することによって、多項式時間で演習の形式にすることができます。定量化されたブール式の真実は PSPACE 完全であるため、$\to$ の生息問題は PSPACE 困難です。
:::
