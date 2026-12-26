---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:cutel-sequents
1. 公理を 2 回上回る $\mathrm{R}{\to}$: $\mathrm{Ax}$ による $p, q \Rightarrow p$、次に $\mathrm{R}{\to}$ による $p \Rightarrow q \to p$ と $\Rightarrow p \to (q \to p)$。
2. $p \vee q$、$\mathrm{R}{\vee}_1$、$\mathrm{R}{\vee}_2$ の $\mathrm{L}{\vee}$。 $\mathrm{L}{\vee}$ のみが導出につながります。その前提となる $p \Rightarrow q \vee p$ と $q \Rightarrow q \vee p$ の後に、公理を介して $\mathrm{R}{\vee}_2$ と $\mathrm{R}{\vee}_1$ が続きます。 $\mathrm{R}{\vee}_1$ の前提 $p \vee q \Rightarrow q$ は、その唯一のルール $\mathrm{L}{\vee}$ が $p \Rightarrow q$ を必要とし、$p \vee q \Rightarrow p$ も同様に失敗するため、導出できません。
3. No: the left sides are different multisets, one with two copies of $p$. Neither is derivable, since each needs $\Rightarrow q$ with only copies of $p$ on the left, and no rule ends in $p, \ldots, p \Rightarrow q$.
:::

::: answer chk:cutel-structural
1. 一連の導出はすべて左側に $r$ を取得します。 the rules and the height stay the same: $p \wedge q, r \Rightarrow q \wedge p$ by $\mathrm{L}{\wedge}$ from $p, q, r \Rightarrow q \wedge p$, by $\mathrm{R}{\wedge}$ from the axioms $p, q, r \Rightarrow q$ and $p, q, r \Rightarrow p$.
2. The derivation is $\mathrm{L}{\to}$ on $p \to q$ with the premises $p \to q, p \Rightarrow p$ and $p, q \Rightarrow q$, both axioms. Part 3 replaces $p \to q$ by $q$ and gives $p, q \Rightarrow q$, the right premise.
3. In the case $A = B \to D$ of contraction, the right premise $\Gamma, A, D \Rightarrow C$ has one copy of $A$ that must be replaced by $D$, and part 3 does this. The left premise keeps both copies of $A$, so the induction hypothesis applies to it directly.左の前提のパート 3 の形式では、$\Gamma, A \to B \Rightarrow C$ は $\Gamma, A \to B \Rightarrow A$ を与えると言いますが、これは誤りです。$p \to q \Rightarrow p \to q$ は導出可能ですが、$p \to q \Rightarrow p$ は導出されません。
:::

::: answer chk:cutel-translation
1. なし。 Every elimination in the term has a variable as its major part: $x$ in $x z$ and $y$ in $y (x z)$.引数 $x z$ は主要な部分ではありません。
2. $x_2 : p, x_3 : q$ のコンテキストで前提用語 $\langle x_3, x_2 \rangle$ を使用した $x_1$ 上の $\mathrm{L}{\wedge}$。$x_2$ を $\operatorname{fst} x_1$ に、$x_3$ を $\operatorname{snd} x_1$ に置き換えます。用語は $\langle \operatorname{snd} x_1, \operatorname{fst} x_1 \rangle$ です。
3. 左側の前提条件にクローズド用語 $N$ があり、右側の前提条件に $x : p \to p$ の用語 $P$ がある場合、リデックスは $(\lambda x{:}p \to p.P) N$ です。
:::

::: answer chk:cutel-hauptsatz
1. ケース 1、$d_1$ は公理で終わるため。カット式 $p$ は $\Gamma$ になり、カットは正しい前提の $p$ の短縮形になります。
2. $\mathrm{R}{\vee}_2$ の前提 $\Gamma \Rightarrow q$ と $\mathrm{L}{\vee}$ の正しい前提 $\Gamma, q \Rightarrow C$ の間の $q$ 上のカット。
3. $10 \cdot 2^{11} - 9 = 20471$、`seq -growth 11` が出力する値。
:::

::: answer chk:cutel-consequences
1. 最後のルールは、$\Rightarrow p$ または $\Rightarrow q$ を前提とした、$\vee$ に対する正しいルールになります。どちらも導出可能ではありません。左側は空、右側はアトムであり、LJ のルールにはそのような結論はありません。
2. $q$。左側の部分は、$\mathrm{L}{\wedge}$ によって $q$、$\mathrm{R}{\vee}_1$ によって $q \Rightarrow q \vee r$ を与えます。 $q$ 原子は、$p \wedge q$ と $q \vee r$ に共通する唯一の原子です。プログラムでも同じことがわかります。
3. 部分式は $p \to p$ と $p$ であるため、$s = 2$ となり、境界は $2 \cdot 2^2 = 8$ になります。最小の高さの導出は高さ $2$ になります。
:::

::: answer chk:cutel-g4ip
1. $\mathrm{L}{\wedge}{\to}$、前提条件は$p \to (q \to r), p, q \Rightarrow r$。次に、$\mathrm{L}0{\to}$ を 2 回実行し、公理によって導出が終了します。
2. $w((p \vee q) \to r) = (1 + 1 + 1) + 1 + 1 = 5$、および$w(p \to r) = w(q \to r) = 3$。どちらも$5$より小さいです。
3. 各前提は、$\prec$ の順序で結論よりも重みが小さくなり、$\prec$ は厳密な順序であるため、分岐の重みは厳密に下がります。 2 つの等しいシーケンスは同じ重みを持ちます。
:::

::: answer chk:cutel-lk
1. $\mathrm{R}{\vee}$ は $\Rightarrow p, \neg p$ を与え、$\mathrm{R}{\to}$ は $p \Rightarrow p, \bot$ を与え、これは公理です。
2. $p = 1$と$q = 0$。検索は $\mathrm{L}{\to}$ を $(p \to q) \to p$ に適用します。左の前提 $\Rightarrow q, p \to q$ は、公理のない原子の列である $\mathrm{R}{\to}$ によって $p \Rightarrow q, q$ になり、代入により $p$ が true、$q$ が false になります。
3. 証明には、すべてのルールが可逆である必要があるため、前提の反駁は結論の反駁となり、探索の失敗は反駁の割り当てを与えます。 LJ では、ルール $\mathrm{R}{\vee}_1$、$\mathrm{R}{\vee}_2$、および $\mathrm{L}{\to}$ の左前提は反転できず、シークエントはすべての代入の下で保持される可能性がありますが、$\Rightarrow p \vee \neg p$ のように導出可能ではありません。 LJ での検索が失敗しても、反論できる割り当ては得られません。 LJ のカウンターモデルは、第 3 章のクリプキ モデルです。
:::

## 演習

::: solution exr:cutel-swap
最後のルールは、$(p \vee q) \wedge r$ または $\mathrm{R}{\wedge}$ 上の $\mathrm{L}{\wedge}$ にすることができます。どちらも派生につながります。 `seq -prove "(p ∨ q) ∧ r ⇒ r ∧ (q ∨ p)"` が出力するものは、最初に $\mathrm{L}{\wedge}$ を受け取ります。

```text
L∧   (p ∨ q) ∧ r ⇒ r ∧ (q ∨ p)
  L∨   p ∨ q, r ⇒ r ∧ (q ∨ p)
    R∧   r, p ⇒ r ∧ (q ∨ p)
      Ax   r, p ⇒ r
      R∨2  r, p ⇒ q ∨ p
        Ax   r, p ⇒ p
    R∧   r, q ⇒ r ∧ (q ∨ p)
      Ax   r, q ⇒ r
      R∨1  r, q ⇒ q ∨ p
        Ax   r, q ⇒ q
rules 10, sequents tried 11
```

$\mathrm{R}{\wedge}$ で終わる導出には、公理上の $\mathrm{L}{\wedge}$ による $(p \vee q) \wedge r \Rightarrow r$ と、上記の $\mathrm{L}{\wedge}$ および $\mathrm{L}{\vee}$ による $(p \vee q) \wedge r \Rightarrow q \vee p$ という前提があります。
:::

::: solution exr:cutel-last-rule
1. $p \wedge q$、$\mathrm{R}{\vee}_1$、$\mathrm{R}{\vee}_2$ の $\mathrm{L}{\wedge}$。 3 つすべてで導出を終了できます。たとえば、公理 $p, q \Rightarrow p$ を介して $\mathrm{L}{\wedge}$ を介して $\mathrm{R}{\vee}_1$ を実行します。
2. $p \to q$ の $\mathrm{L}{\to}$ のみ。公理には左側に $q$ が必要です。公理 $p \to q, p \Rightarrow p$ および $p, q \Rightarrow q$ を前提とした導出が終了します。
3. $\mathrm{L}{\bot}$と$\mathrm{R}{\wedge}$。両端の派生: $\mathrm{L}{\bot}$ を一度に、および $\mathrm{R}{\wedge}$ と各前提の $\mathrm{L}{\bot}$。
:::

::: solution exr:cutel-cut-formula
この用語は、関数 $\lambda x{:}p \to p.x$ が変数ではないアプリケーションであるため、翻訳では最初に関数の型を証明し、それをカットします。カット式はその型、$(p \to p) \to p \to p$ です。導出には $13$ ルールがあります。カットを削除すると、$(\lambda x{:}p \to p.x)(\lambda y{:}p.y) \to_\beta \lambda y{:}p.y$ のステップと一致します。プログラムは `cut on (p → p) → p → p: premises of 5 and 7 rules, 13 steps, 2 rules after` を報告し、カットフリー導出には $\lambda x_1{:}p.x_1$ という用語があり、これは変数の名前までのリダクションです。
:::

::: solution exr:cutel-translate
2 つの抽象化により、$\mathrm{R}{\to}$ が 2 回得られます。アプリケーション $x\,(\operatorname{snd} y)$ は主要部分として変数 $x$ を持っているため、$q \to r$ では $\mathrm{L}{\to}$ になります。その左側の前提は、引数 $\operatorname{snd} y$ を証明します。その主な部分は変数 $y$ であるため、公理を介して $p \wedge q$ 上の $\mathrm{L}{\wedge}$ になります。カットはありません。 `seq -cut` プリント

```text
R→   ⇒ (q → r) → p ∧ q → r
  R→   q → r ⇒ p ∧ q → r
    L→   q → r, p ∧ q ⇒ r
      L∧   q → r, p ∧ q ⇒ q
        Ax   q → r, p, q ⇒ q
      Ax   p ∧ q, r ⇒ r
rules 6, cuts 0
```

そして、変数の名前まで同じ用語である $\lambda x_1{:}q \to r.\lambda x_2{:}p \wedge q.x_1\,(\operatorname{snd} x_2)$ を読み戻します。
:::

::: solution exr:cutel-eliminate-hand
ステップ 1: 左側の前提条件は $\mathrm{R}{\wedge}$ で終了し、右側の前提条件は $p \wedge p$ 上の $\mathrm{L}{\wedge}$ で終了するため、ケース 3 が適用されます。カットは、$p, p \Rightarrow p$ ($\mathrm{R}{\wedge}$ の最初の前提、$p$ によって弱体化) と $\mathrm{L}{\wedge}$ の前提 $p, p, p \Rightarrow p$ の間の $p$ のカットになります。次に、$\mathrm{R}{\wedge}$ の 2 番目の前提 $p \Rightarrow p$ と結果の間の $p$ のカットが来ます。

ステップ 2: 最初の新しいカットには、左側に公理があります (ケース 1)。これは、$p, p, p \Rightarrow p$ における $p$ の短縮形となり、公理 $p, p \Rightarrow p$ が得られます。

ステップ 3: 2 番目のカットには左側に公理 $p \Rightarrow p$ があり、ケース 1 が再びあり、短縮すると公理 $p \Rightarrow p$ が得られます。

3 つのステップで 1 つのルールが残ります。その下に $\mathrm{R}{\to}$ があると、項 $\lambda x_1{:}p.x_1$ の公理 $p \Rightarrow p$ に対する導出は $\mathrm{R}{\to}$ になります。プログラムは `cut on p ∧ p: premises of 3 and 2 rules, 3 steps, 1 rules after` を出力します。
:::

::: solution exr:cutel-not-invertible
1. $(p \to q) \to r \Rightarrow (p \to q) \to r$ を取得してください。これは G4ip で派生可能です。 `seq -prove` が与える

```text
R→   (p → q) → r ⇒ (p → q) → r
  L→→  (p → q) → r, p → q ⇒ r
    R→   p → q, q → r ⇒ p → q
      L0→  p → q, q → r, p ⇒ q
        Ax   q → r, p, q ⇒ q
    Ax   p → q, r ⇒ r
rules 6, sequents tried 6
```

$(p \to q) \to r$ のルール $\mathrm{L}{\to}{\to}$ は、左側の前提 $q \to r \Rightarrow p \to q$ を使用して終了シーケンス自体に適用され、`seq -prove "q → r ⇒ p → q"` は派生を検出せず、失敗した分岐 $q \to r \Rightarrow p \to q$、$q \to r, p \Rightarrow q$ を伴います。

2. $\mathrm{R}{\to}$ は可逆であるため、アルゴリズムは $\mathrm{L}{\to}{\to}$ の前に $\mathrm{R}{\to}$ を適用します。その後、左側に $p \to q$ があり、$\mathrm{L}{\to}{\to}$ の左側の前提が導出されます。
:::

::: solution exr:cutel-interpolant
1. $q$。左側の部分は $p$ と $p \to q$ を与えるため、$q$ になります。 $q$ の場合、右側の部分は $r \wedge s$ となり、$r$ になります。 $p \wedge (p \to q)$ と $q \to r \wedge s$、$r$ の共通原子は $q$ のみです。
2. $q$、@chk:cutel-consequences と同様。
3. 順序は導出可能であるため、定理は補間式を与えます。その原子は $p$ と $q \to q$ に存在する必要がありますが、そのような原子は存在しません。式 $\top$ は内挿です。$p \Rightarrow \top$ と $\top \Rightarrow q \to q$ は導出可能です。
:::

::: solution exr:cutel-de-morgan
証明者は、$9$、$8$、$10$ ルールを使用して最初の 3 つを導出し、$\neg(p \wedge q) \to \neg p \vee \neg q$ で失敗します。

```text
no derivation, 8 sequents tried; a failed branch:
0  ⇒ ¬(p ∧ q) → ¬p ∨ ¬q
1  ¬(p ∧ q) ⇒ ¬p ∨ ¬q
2  p → ¬q ⇒ ¬p ∨ ¬q
3  p → ¬q ⇒ ¬p
4  p → ¬q, p ⇒ ⊥
5  p, ¬q ⇒ ⊥
```

ルール $\mathrm{L}{\wedge}{\to}$ は $\neg(p \wedge q)$ を $p \to \neg q$ に変換します。その後、検索では論理和の側を選択する必要があります。 $\neg p$ のブランチには、$p$ および $\neg q$ からの $\bot$ が必要ですが、これは $q$ がないと不可能です。 $\neg q$ のブランチも同様に失敗します。この失敗は論理和の性質を反映しています。証明では、$\neg(p \wedge q)$ のみから $\neg p$ と $\neg q$ のどちらが成立するかを決定する必要があります。何も成り立たないルートとその上の 2 つの世界 ($p$ と $q$ の 1 つ) を持つ第 3 章のクリプキ モデルは、この法則を否定します。 LK では、`seq -lk` は次のように導出します。

```text
R→   ⇒ ¬(p ∧ q) → ¬p ∨ ¬q
  L→   ¬(p ∧ q) ⇒ ¬p ∨ ¬q
    R∨   ⇒ ¬p ∨ ¬q, p ∧ q
      R∧   ⇒ p ∧ q, ¬p, ¬q
        R→   ⇒ ¬p, ¬q, p
          Ax   p ⇒ ¬q, p, ⊥
        R→   ⇒ ¬p, ¬q, q
          R→   p ⇒ ¬q, q, ⊥
            Ax   p, q ⇒ q, ⊥, ⊥
    L⊥   ⊥ ⇒ ¬p ∨ ¬q
```

各行は、プログラムが保持する順序で式とともにルールの結論を示します。
:::

::: solution exr:cutel-growth-g4ip
`seq -growth 12` は列 $1$、$9$、$27$、$75$、$195$、$483$、$1155$、$2691$、$6147$、$13827$、$30723$、$67587$、 $147459$。 $(g_n - 3)/2^n = 3n$ が示す商
$$ g_n = 3n \cdot 2^n + 3 \qquad (n \geq 1), $$
これは、$1$ から $12$ までのすべての $n$ に対して当てはまります。たとえば、$g_{12} = 36 \cdot 4096 + 3 = 147459$ です。導出が 1 つの公理である $n = 0$ には当てはまりません。比率 $g_n / (10 \cdot 2^n - 9)$ は、$3n/10$ と同様に無限大になる傾向があるため、証明者の導出は、@prop:cutel-growth のカットフリー導出よりも、$n$ とともに増加する係数分大きくなります。これは、1 つの家族に対する 1 人の証明者の測定値です。公式を証明するわけではありません。
:::

::: solution exr:cutel-lean-term
```lean
import Mathlib.Tactic.ITauto

theorem f16 (A : Prop) : ¬¬(¬¬A → A) := by itauto
#print axioms f16  -- does not depend on any axioms

theorem f16term (A : Prop) : ¬¬(¬¬A → A) :=
  fun h => h (fun nna => (nna (fun a => h (fun _ => a))).elim)
#print axioms f16term  -- does not depend on any axioms
```

この用語では、$h$ が $\neg\neg A \to A$ に反論します。 $\bot$ に到達するには、$nna : \neg\neg A$ を $A$ の証明に導く関数に $h$ を適用します。その証明は、$nna$ を $A$ の反駁に適用します。つまり、$a : A$ が与えられた場合、$a$ に対する定数関数は $\neg\neg A \to A$ の証明であり、$h$ はそれを反駁します。結果は $\bot$ の証明であり、`.elim` はそれを $A$ の証明に変えます。

式 20 では、`itauto` はメッセージ `itauto failed` とゴール `h0 : (A → B) → B, h1 : B → A ⊢ A` で失敗します。この式には直観的な証明はありません。@prop:cutel-g4ip-equivalent と @sec:cutel-g4ip の表、または第 3 章のクリプキのカウンターモデルがそれを示しています。これは古典的なトートロジーであり、`seq -lk` はそれを導き出します。
:::

::: solution exr:cutel-lk-tautology
1. $\mathrm{R}{\vee}$ は $\Rightarrow p \to q, q \to p$ を与えます。 $p \to q$ 上の $\mathrm{R}{\to}$ は $p \Rightarrow q, q \to p$ を与え、$q \to p$ 上の $\mathrm{R}{\to}$ は $p, q \Rightarrow q, p$ という公理を与えます。 `seq -lk` は同じ 4 つのルールを出力します。
2. LJ が $\Rightarrow (p \to q) \vee (q \to p)$ を導出した場合、@prop:cutel-disjunction によって $\Rightarrow p \to q$ または $\Rightarrow q \to p$ が導出されます。割り当て $p = 1$、$q = 0$ は最初の割り当てに反論し、$p = 0$、$q = 1$ は 2 番目の割り当てに反論します。しかし、LJ の各規則は、代入の下で成り立つ前提を、その代入の下で成り立つ結論に導くため、すべての代入の下で成り立つ順序のみを導き出します。したがって、LJ は式を導出しません。 `seq -prove` はブランチ $\Rightarrow (p \to q) \vee (q \to p)$、$\Rightarrow p \to q$、$p \Rightarrow q$ で失敗します。
:::

::: solution exr:cutel-admissible-proof
1. Each part is by induction on the height $h$ of the given derivation $d$, as part 1. Suppose that the last rule of $d$ does not act on the formula in question. Then each premise contains it in the same place (a left rule removes only its principal formula, and the left premise of $\mathrm{L}{\to}$ removes nothing; a right rule keeps the left side). So the induction hypothesis applies to the premises, and the same rule finishes. An axiom or $\mathrm{L}{\bot}$ whose atom or $\bot$ is not the formula in question stays an axiom or $\mathrm{L}{\bot}$. The new cases:

- Part 2: if the last rule is $\mathrm{L}{\vee}$ on $A \vee B$, its premises are the two sequents wanted.
- Part 3: if the last rule is $\mathrm{L}{\to}$ on $A \to B$, its right premise is $\Gamma, B \Rightarrow C$.
- Part 4: if the last rule is $\mathrm{R}{\to}$, its premise is $\Gamma, A \Rightarrow B$. If it is a left rule, use the induction hypothesis on the premises with $A \to B$ on the right. For the left premise of $\mathrm{L}{\to}$, weaken it by $A$ (@lem:cutel-weaken) instead. It cannot be an axiom, and with $\mathrm{L}{\bot}$, take $\mathrm{L}{\bot}$ with the new sequent.
- Part 5: if the last rule is $\mathrm{R}{\wedge}$, its premises are the two sequents. A left rule goes as in part 4, with weakening not needed. It cannot be an axiom; with $\mathrm{L}{\bot}$, take $\mathrm{L}{\bot}$ with the new right side.

In each case the new derivation is no higher than $d$.
2. If the last rule is $\mathrm{L}{\to}$ on a formula $E \to F$ of $\Gamma$, with $\Gamma = \Gamma', E \to F$, its premises are $\Gamma, A, A \Rightarrow E$ and $\Gamma', F, A, A \Rightarrow C$, both of height less than $h$. The induction hypothesis gives $\Gamma, A \Rightarrow E$ and $\Gamma', F, A \Rightarrow C$, and $\mathrm{L}{\to}$ gives $\Gamma, A \Rightarrow C$. If it is $\mathrm{R}{\to}$ with $C = E \to F$, its premise is $\Gamma, A, A, E \Rightarrow F$;帰納法仮説は $\Gamma, A, E \Rightarrow F$ を与え、$\mathrm{R}{\to}$ は $\Gamma, A \Rightarrow C$ を与えます。
3. The right side of a sequent of LJ is one formula. Weakening on the right would make two formulas, and a contraction on the right has no two copies to contract.
:::

::: solution exr:cutel-hauptsatz-cases
1. $d_1$ は、$A \to B$ の $\mathrm{L}{\to}$ で終わり、$\Gamma = \Gamma', A \to B$ で終わるため、その前提は $\Gamma \Rightarrow A$ と $\Gamma', B \Rightarrow D$ を派生します。 Part 3 of @prop:cutel-inversion turns $d_2$, a derivation of $\Gamma', A \to B, D \Rightarrow C$, into a derivation $d_2'$ of $\Gamma', B, D \Rightarrow C$ that is no higher. A cut on $D$ between the right premise of $d_1$ and $d_2'$ gives $\Gamma', B \Rightarrow C$. The cut formula is the same, and the sum of heights is less, since the premise is lower than $d_1$ and $d_2'$ is no higher than $d_2$.次に、$d_1$ の左前提 $\Gamma \Rightarrow A$ を変更せずに $\mathrm{L}{\to}$ とすると、$\Gamma \Rightarrow C$ が得られます。
2. $d_1$ は $D$ の正しいルールで終わり、$d_2$ は $\Gamma = \Gamma', E \to F$ の $E \to F$ の $\mathrm{L}{\to}$ で終わります。その敷地は $\Gamma, D \Rightarrow E$ と $\Gamma', F, D \Rightarrow C$ を導き出します。 $d_1$ と最初の $D$ の間のカットは $\Gamma \Rightarrow E$ になります。 @prop:cutel-inversion のパート 3 は、$d_1$ をそれ以上の $\Gamma', F \Rightarrow D$ の派生に変換し、2 番目の前提で $D$ をカットすると $\Gamma', F \Rightarrow C$ になります。どちらのカットでも、式は $D$ であり、正しい前提は $d_2$ よりも低くなります。次に、$E \to F$ 上の $\mathrm{L}{\to}$ は $\Gamma \Rightarrow C$ になります。
3. $d_1$ は、$\Gamma \Rightarrow A$ または $\Gamma \Rightarrow B$ からの $\mathrm{R}{\vee}_1$ または $\mathrm{R}{\vee}_2$ で終了し、$d_2$ は、$A \vee B$ 上の $\mathrm{L}{\vee}$ で終了し、前提条件 $\Gamma, A \Rightarrow C$ および $\Gamma, B \Rightarrow C$ があります。 $\mathrm{R}{\vee}_1$ の場合、$\Gamma \Rightarrow A$ と $\Gamma, A \Rightarrow C$ の間の $A$ をカットすると、$\Gamma \Rightarrow C$ と $|A| < |A \vee B|$ になります。前提の$\Gamma, B \Rightarrow C$は使用しません。 $\mathrm{R}{\vee}_2$は$B$と同じです。
:::

::: solution exr:cutel-interpolation-proof
1. パート 2 の $A \vee B$ 上の $\mathrm{L}{\vee}$: パート 2 の $A$ と $B$ を使用して、$\Gamma_1$ と $\Gamma_2', A, C$、および $\Gamma_1$ と $\Gamma_2', B, C$ に原子を含む $I_1$ と $I_2$ を与えます。したがって、$I_1 \wedge I_2$ の原子は $\Gamma_1$ と $\Gamma_2', A \vee B, C$ に発生します。パート 2 の $A \to B$ 上の $\mathrm{L}{\to}$: $J$ の原子は $\Gamma_1$ と $\Gamma_2, A$ にあり、$A$ は $\Gamma_2$ にある $A \to B$ に発生します。式 $K$ の原子は $\Gamma_1$ と $\Gamma_2', B, C$ にあり、$B$ は $A \to B$ に発生します。したがって、$J \wedge K$ の原子は $\Gamma_1$ と $\Gamma_2, C$ に発生します。
2. 同じ分割の場合、左側の前提では、$\Gamma_1 \Rightarrow J$ と $\Gamma_2, J \Rightarrow A$ を組み合わせた $J$ が得られます。 $J$ の原子は $\Gamma_2, A$ に出現しますが、$A$ はパート 1 からのものであるため、$J$ には $\Gamma_2, C$ にない原子が含まれる可能性があります。また、式 $A \to B$ はパート 1 にあるため、$\mathrm{L}{\to}$ から $A \to B$ を適用できないパート 2 側では、$\Gamma_2, J \Rightarrow A$ は役に立ちません。
3. $I$ を $A \mid \; \Rightarrow B$ の内挿値とします。原子はありません。 $I$ の帰納法により、$\bot$ と $\wedge$、$\vee$、および $\to$ から構築されたすべての式は、LJ において $\bot$ または $\top$ と同等になります。たとえば、$\top \to \bot$ は、$\bot$ および $\bot \to D$ から $\top$ と同等です。 $I$ が $\bot$ と同等の場合、$A \Rightarrow I$ とカットにより $A \Rightarrow \bot$ が得られます。 $I$ が $\top$ と同等の場合、$\Rightarrow I$ と $I \Rightarrow B$ によるカットにより $\Rightarrow B$ が得られます。 @thm:cutel-hauptsatzにより、カットを除去することができます。
:::

::: solution exr:cutel-g4ip-terminates
1. $\mathrm{L}{\wedge}{\to}$。新しい重み $w((A \wedge B) \to E) = w(A) + w(B) + w(E) + 2 = w(A \to (B \to E))$ では、前提と結論は同じ重みになります。他のルールはまだ減少しています。
2. $\mathrm{L}{\vee}{\to}$ では、合計は $w(A) + w(B) + w(E) + 2$ から $w(A) + w(B) + 2w(E) + 2$ に変化し、$w(E) \geq 1$ 以降はより大きくなります。したがって、合計は減少する尺度ではありませんが、新しい各式は削除された式よりも軽くなり、マルチセット注文ではこれがわかります。
3. $(p \to q) \to p$ のルール $\mathrm{L}{\to}$ は、同じシーケンスに適用される場合、左側の前提 $(p \to q) \to p \Rightarrow p \to q$ を持ちます。そのため、前提と結論は等しく、それらの重みも同様です。
:::

::: solution exr:cutel-gentzen1935
1. $d_2$ を $\Gamma, D, D \Rightarrow C$ から $\Gamma, D \Rightarrow C$ への短縮で終了させます。カットを押し上げるには、前提条件で $d_1$ ($D$ によって弱体化) をカットします。これにより、右下の前提を持つ $\Gamma, D \Rightarrow C$ が得られます。ただし、$D$ のコピーが 1 つまだ存在しており、$d_1$ とこの結果の間に 2 番目のカットが必要です。その正しい前提は、最初のカット除去の出力であり、その高さは $d_2$ の高さに制限されません。したがって、$(|D|, h(d_1) + h(d_2))$ ペアは下落する必要はありません。
2. ミックスでは、$D$ のすべてのコピーが正しい前提から一度に削除されます。 $d_1$ と $\Gamma, D, D \Rightarrow C$ を組み合わせると、$\Gamma, D \Rightarrow C$ と組み合わせる場合と同じ結論が得られますが、正しい前提の方が低くなります。 2 番目のステップは必要ありません。
3. カットとは、ミックスの後に弱体化が続き、ミックスによって削除された $D$ のコピーが、カットによって削除されたコピーを超えて元に戻されるものです。ミックスとは、$D$ のコピーを 1 つに減らし、その後にカットを行う一連の短縮です。
4. 高さを維持した収縮、@thm:cutel-admissible。当社の LJ には短縮ルールがないため、項目 1 のケースは発生しません。 @lem:cutel-cut の証明が $D$ の 2 つのコピーと一致する場合、公理のあるケース 1 では、定理によってそれらが短縮されます。
:::

::: solution exr:cutel-dyckhoff1992
1. シーケンスの両側の接続詞を数えます。 LJ$^-$ の各ルールには、結論よりも接続詞が少ない前提が含まれています。右側のルールと $\mathrm{L}{\wedge}$、$\mathrm{L}{\vee}$ は 1 つを削除し、新しいルールは左側の前提で $A \to B$ と $C$ を $A$ に置き換え、右側の前提で $A \to B$ を $B$ に置き換えます。したがって、すべての分岐の長さは最大でも末尾シーケンスの接続詞の数になり、検索は停止します。
2. $\Rightarrow \neg\neg(p \vee \neg p)$ の派生は、左側が空であるため、$\mathrm{R}{\to}$ で終わる必要があり、$\neg(p \vee \neg p) \Rightarrow \bot$ が必要です。このための唯一のルールは、$\Rightarrow p \vee \neg p$ を前提とした $(p \vee \neg p) \to \bot$ の新しいルールです。それには、ルールが与えられない $\Rightarrow p$ が必要か、ルールが与えられない $p \Rightarrow \bot$ が必要な $\Rightarrow \neg p$ が必要です。したがって、LJ$^-$ はシーケンスを導出しません。この式には第 3 章のクローズドタームがあり、@thm:cutel-translation が適用されるため、LJ はこれを導き出します。
3. `seq -prove "¬¬(p ∨ ¬p)"`が与える

```text
R→   ⇒ ¬¬(p ∨ ¬p)
  L∨→  ¬(p ∨ ¬p) ⇒ ⊥
    L→→  ¬p, ¬¬p ⇒ ⊥
      R→   ¬p, ⊥ → ⊥ ⇒ ¬p
        L0→  ¬p, ⊥ → ⊥, p ⇒ ⊥
          L⊥   ⊥ → ⊥, p, ⊥ ⇒ ⊥
      L⊥   ¬p, ⊥ ⇒ ⊥
rules 7, sequents tried 7
```

LJ では、証明で $\neg(p \vee \neg p)$ が 2 回使用されます。1 回目は $\neg p$ を反論するため、もう 1 回目は内部で $p$ を使用します。 G4ip では、$\mathrm{L}{\vee}{\to}$ ルールにより $\neg(p \vee \neg p)$ が $\neg p$ と $\neg\neg p$ に分割され、それぞれが 1 回使用されます。$\mathrm{L}{\to}{\to}$ は $\neg\neg p$ を使用し、$\mathrm{L}0{\to}$ は $p$ の $\neg p$ を使用します。したがって、$\mathrm{L}{\vee}{\to}$ は 2 番目の使用の作業を行います。
:::
