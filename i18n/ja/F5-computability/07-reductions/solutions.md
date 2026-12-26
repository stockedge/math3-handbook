---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:rice-reductions
1. はい: 偶数の $x$ の場合は $f(x) = 0$、奇数の $x$ の場合は $f(x) = 1$。いいえ: $0 \in \{ 0 \}$ には $f(0) \in \emptyset$ が必要です。
2. いいえ、偶数は無限で、$\{ 0 \}$ に減ります。
3. $\pi$ は $\mathbb{N}^2$ から $\mathbb{N}$ への全単射であるため、これは単射です。
:::

::: answer chk:rice-programs
1. $e \mapsto g(e)$ 自体: $e \in K$ のときは正確に $\varphi_{g(e)}(7) = 0$。
2. はい。 $e$ をデコードし、命令をカウントします。
3. はい。 $e \in K$ の場合は $W_{g(e)} = W_0 = \mathbb{N}$、そうでない場合は $W_{g(e)} = \emptyset \ne W_0$。
:::

::: answer chk:rice-theorem
1. 1 つ目は自明ではないインデックス セットであるため、決定できません。 2 番目は決定可能です。$3$ ステップの $3$ で $P_e$ を実行します。
2. 定数 $0$、$P_0$ の関数。
3. $W_u = \emptyset$ は有限であるため、$u \in A$ となり、2 番目のケースが適用されます: $K \le_1 \mathbb{N} \setminus A$。
:::

::: answer chk:rice-pcp
1. $1, 2$ は、$ab \cdot b = a \cdot bb$ と $a \cdot bb = ab \cdot b$ のそれぞれに一致します。
2. $\frac{\# A 1}{\# B \sqcup 1}$、次に $\frac{1}{1}$、次に $\frac{\#}{\#}$。
3. 構成の右端にブランクがあると、実行中には何も変化しません。いずれにせよ、ヘッドはそこでブランクを読み取ります。
:::

::: answer chk:rice-word
1. はい: どちらも空の単語に還元されます。これらのクラスは、$a$ が $1$ として、$b$ が $-1$ として、グループ $\mathbb{Z}$ を形成します。
2. 行 $B, 1 \mapsto 1, \mathrm{R}, H$、ルール $B 1 \to 1 H$ として使用されます。
3. はい、正確に 1 つです。すべてのタイルには $b = c = 0$ があり、すべての行には $0000$ が表示されます。
:::

::: answer chk:rice-church
1. これがないと、数値がすべて同じ値になる可能性があります。要素 $0$ と $S(0) = 0$ が 1 つある構造では、$S$ は単射です。
2. $\forall t \, \forall x \, \bigl( \mathsf{Q}_A(t, x) \wedge \mathsf{C}_{\sqcup}(t, x) \to \mathsf{Q}_B(S(t), S(x)) \wedge \mathsf{C}_1(S(t), x) \wedge F(t, x) \bigr)$。
3. いつもではありません。ブランク テープ上のビジー ビーバーの場合は、$(0, 0)$ でのみ $\mathsf{Q}_A$ が true、$(1, 1)$ でのみ $\mathsf{Q}_B$、他のすべての $\mathsf{Q}_q$ が空、および $\iota$ と $\mathsf{C}_1(1, 0)$ が必要な場合のみ $\mathsf{C}_a$ が true の $\mathbb{N}$ を取得します。次に、$F$ のない $\alpha$、$\iota$、および $\rho$ が保持され、$\eta$ は失敗します。はい: 停止しない実行の意図された構造は依然として残りを満たしており、$\eta$ を満たしていません。
:::

::: answer chk:rice-mathematics
1. いいえ: $\det A = -1$、つまり $A^k \ne 0$。いいえ: $B^4 = -B$ 以降、$B$ の権限は $\pm B$、$\pm B^2$、および $\pm B^3$ であり、$0$ はありません。
2. $K$ のディサイダーは、すべての $e$ に対して 1 つのプログラムでなければなりません。 2 つのプログラムのうち 1 つがそれぞれの $e$ に適しているとわかっていても、単一のプログラムは得られません。
3. はい。単一の質問が決定可能です。$x = 1, y = 0$ が解決策であるため、「はい」と答えるプログラムがそれを決定します。
:::

## 演習

::: solution exr:rice-index-sets
1 番目と 3 番目は、$\varphi_e$ のみに依存するため、インデックス セットです。どちらも自明ではないため、@thm:rice-rice によってどちらも決定できません。 2 番目は、パディング補題によって設定されたインデックスではなく、決定可能です。
:::

::: solution exr:rice-pcp-small
一致は $2, 1, 1, 3$ です。両方の単語は $101111110$ です。 2 番目のインスタンスでは、$\frac{ab}{aba}$ で始まる一致により、最下位が $a$ だけ先に残ります。次のドミノは、$ab$ と $aaba$、または $ba$ と $ab$ を比較しますが、どちらも失敗します。 $\frac{ba}{b}$ で始まる試合では、トップが $a$ だけ先に残ります。次のドミノは、$aab$ と $aba$、または $aba$ と $b$ を比較しますが、どちらも失敗します。
:::

::: solution exr:rice-decidable-reduces
$b_1 \in B$ と $b_0 \notin B$ を考えてみましょう。 $x \in A$ の場合は $f(x) = b_1$、そうでない場合は $f(x) = b_0$ にします。 $A$ は決定可能であるため、これは合計であり、計算可能です。 $K$ は $\emptyset$ でも $\mathbb{N}$ でもありません: $0 \in K$ および $22 \notin K$。
:::

::: solution exr:rice-one-matrix
$A^k = 0$ の場合、$\mathbb{C}$ 上の $A$ のすべての固有値 $\lambda$ は $\lambda^k = 0$ を持つため、特性多項式は $t^3$ になります。ケイリーとハミルトンの定理によると、$A^3 = 0$。したがって、$A^3$ を計算することで問題が決まります。
:::

::: solution exr:rice-constant
$g$ の場合: $\varphi_{g(e)}$ は、$e \in K$ の場合は定数 $0$ であり、そうでない場合はどこにも定義されないため、$g$ は $K$ をセットに換算します。 Rice の場合: セットはインデックス セットであり、$22$ ではなく $0$ が含まれるため、決定できません。
:::

::: solution exr:rice-pcp-bound
$b$ が与えられた場合、プログラムは問題を決定します。つまり、最大 $b(n)$ 個の有限個のドミノのすべてのシーケンスを試し、一致するものがあれば「はい」と答えます。これは @thm:rice-pcp と矛盾します。
:::

::: solution exr:rice-semi-thue
@thm:rice-word-semigroups の証明から $T_{M_K}$ を使用します。 $T_{M_K}$ は 1 つの状態を持つワードに対して決定的であるため、$[q_0 1^e]$ からの前方導出が実行に続き、したがって $e \in K$ のときに正確に $[q_0 1^e] \Rightarrow^* [h]$ になります。
:::

::: solution exr:rice-satisfiable
$\sigma$ には、$\neg \sigma$ が無効なときのモデルが存在します。モデルのディサイダーは、@thm:rice-church に対して有効性を決定します。プログラムがモデルを使用して文をリストすると、有効ではない文 $\sigma$ がリストに $\neg \sigma$ を含むものとしてリストされます。 @prop:henk-listable のプログラムの横で実行すると、各 $\sigma$ が 1 つのリストに表示され、これが有効性を決定します。
:::

::: solution exr:rice-k-complete
$P_c$ を $(x, y)$ 上で $\Phi(a, x)$ を実行し、$0$ を出力させます。 $f(x) = s^1_1(c, x)$にしましょう。次に、任意の入力の $P_{f(x)}$ は、$x \in W_a$ の時点で停止するため、$f(x) \in K \iff x \in A$ になります。 $f$ は @exr:halt-smn-length によって注入されます。
:::

::: solution exr:rice-rice1953
$W_e$ はそのドメインであるため、$\{ e : W_e \in \mathcal{C} \}$ は $\varphi_e$ のみに依存し、インデックス セットになります。 $\mathcal{C} = \{ \emptyset \}$ の場合、空の関数のインデックス $u = 22$ はセット $E$ 内にあり、証明により $K \le_1 \mathbb{N} \setminus E$ が得られます。
:::

::: solution exr:rice-post1946
各 $c_i$ を $\kappa$ で $0 1^i$ に置き換えます。すべてのコード化された単語は、文字 $0$ で一方向にブロック $0 1^i$ に分割されます。したがって、$\kappa(x) = \kappa(y)$ は $x = y$ を意味します。シーケンスは、先頭の単語の $\kappa$ が末尾の単語の $\kappa$ と等しい場合、つまり古いインスタンスと正確に一致する場合に、コード化されたインスタンスと一致します。コーディングは計算可能であるため、問題は 2 文字にわたる問題に縮小されます。
:::

::: solution exr:rice-compute
1. $1, 2, 3, 1, 4$ と単語 $abcaaabc$ を一致させます。最初の 3 つは最大 $30$ のドミノと一致しません。
2. ブロックは、$A \sqcup$、$1 B \sqcup$、$A 1 1$、$B \sqcup 1 1$、$A \sqcup 1 1 1$、$1 B 1 1 1$、$1 1 H 1 1$、次に $1 1 H 1$、$1 1 H$、$1 H$、$H$ です。最初の 7 つは、空白が追加された $6$ ステップの実行です。
3. $36$ ドミノと $102$ 文字: それぞれ星が付いた $50$ 文字、および $\star \$ZZQ4QXZ14\,133$ ステート。
4. $12$ は、@fig:rice-thue の $13$ ワードを介してステップを進みます。
:::

::: solution exr:rice-lean
```lean
open Nat.Partrec in
theorem out_zero_not_computable :
    ¬ComputablePred fun c : Code => (0 : ℕ) ∈ c.eval 0 := by
  have h := ComputablePred.rice₂ {c : Code | (0 : ℕ) ∈ c.eval 0}
    (fun cf cg e => by simp [e])
  intro hc
  rcases h.1 hc with h0 | h1
  · have : Code.zero ∈ {c : Code | (0 : ℕ) ∈ c.eval 0} := Part.mem_some 0
    rw [h0] at this
    simp at this
  · have : Code.succ ∈ {c : Code | (0 : ℕ) ∈ c.eval 0} := by
      rw [h1]; trivial
    simp [Code.eval] at this
```

コードのセットはインデックス セットであるため、`rice₂` は空またはすべてであることを示します。 `Code.zero` は $0$ を返し、その中に含まれますが、`Code.succ` は $1$ を返しますが、含まれません。
:::
