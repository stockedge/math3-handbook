---
title: ソリューション
---

## 小切手の答え

::: answer chk:blue-history
1. 彼は、自然数から複素数までの数体系を構築するランダウの *Grundlagen der Analysis* をチェックしました。彼は1977年に博士論文を書き終えた。
2. HOL Light はほとんどの証拠をチェックしました。平面グラフのリストはプログラムから取得したもので、ニプコウらはリストが完全であることをイザベルにチェックインさせていました。
3. 第一に、大規模な証明には大規模なライブラリが必要であり、ライブラリは定理よりも価値があることがよくあります。 2 つ目: 大規模な証明には多くの人員が必要なので、作業を共有できる計画が必要です。
:::

::: answer chk:blue-blueprint
1. ノード `def:gcd` および `def:prime`。
2. サイクルにより、あるノードが他のノードを通じてそれ自体に依存するようになります。この場合、使用するノードの後に​​各ノードがリストされる順序はなく、そのノードの証明は循環的になります。
3. はい。 Lean で記述されているが証明されていない補題を証明に使用するノードを考えます。 `leanblueprint` については、`sorry` を通じて補題を使用できるため、証明の準備ができています。この章では、補題が証明されるまで準備が整いません。
:::

::: answer chk:blue-lte
1. 証明は長くてデリケートで、全文を読んだ人はほとんどいなかったため、彼はそれについて小さな疑問を抱いていました。正式な証明では各ステップをチェックし、他の誰も読んでいないステップもチェックします。
2. これは証明の最も難しい部分を保持しており、残りの凝縮された数学なしで述べたり証明したりすることができました。それが完了すると、主な議論に対する疑問は消えました。
3. 厳密に形式的な声明を含む作品の一部。人々はそれがどのように使用されるかを知らずにそれを証明することができますし、他の人はそれが証明される前にそれを使用することができます。
:::

::: answer chk:blue-pfr
1. $A$ が部分空間の場合、$A + A = A$ となるため、$K = 1$ は機能し、$A$ はそれ自体の 1 つの変換によってカバーされます。予想によれば、この場合に近い集合は部分空間に近いと言えます。
2. ルザ距離には、エントロピーの法則の記述のみが必要です。 Lean では、証明がまだ `sorry` である間に補題を使用できるため、これらのステートメントが Lean になるとすぐに、ルザ距離の作業を開始できます。
3. 最長のパスには 17 ノードがあります。その上の各ノードは、ノードが完了した後でのみ開始できるため、ワーカーの数に関係なく、パスには 17 日かかります。
:::

::: answer chk:blue-flt
1. $a^n + b^n = c^n$ と $p$ が $n$ を割ると、$(a^{n/p})^p + (b^{n/p})^p = (c^{n/p})^p$ になります。各 $n \ge 3$ は素因数 $p \ge 3$ を持つか、4 で割り切れます。 $n = 4$ と $n = 3$ の場合はフェルマーとオイラーの古い定理であるため、素数 $p \ge 5$ のみが残ります。
2. これは、プロジェクトが 1989 年末までに発行されたステートメントのリストからLeanの定理を証明し、これらのステートメントを証明なしでLeanで記述することを意味します。 1977 年のマズールの定理 (図の灰色のノード) はそのような記述です。
3. 現代の数論の主要な目的を、他の人が使用できる形式で Mathlib に取り込むこと。または: 人々が最新の証明をノードごとに追跡できるドキュメントを提供すること。
:::

::: answer chk:blue-contribute
1. ブループリントは、どのノードが準備ができているか、誰も作業していないノード、そして紙上の証明が何であるかを示します。紙面での証明がなければ、ノードのLeanコードを書くのは困難です。
2. ノード上で `#print axioms` を実行します。 `sorryAx` がリストにある場合は、証明または証明が使用するノードで `sorry`: を見つけます。使用しているノード内にある場合、そのノードは正常ですが、他のノードから警告が発生します。
3. 小さなプルリクエストはすぐにレビューでき、間違いも簡単に見つけられます。大きいものは待機時間が長くなり、待機中に他の人の作業と衝突する可能性があります。
:::

## ソリューション

::: solution exr:blue-read-frontier
準備ができているノードは `prop:divides-rules`、`thm:division-algorithm`、`def:coprime`、`def:prime` です。使用するノードはすべて証明されています。他の人たちは待っています。ノード `thm:bezout` は、`prop:divides-rules` および `thm:division-algorithm` を待ちます。ノード `lem:div-coprime-divides` は、`thm:bezout` および `def:coprime` を待ちます。 Euclid の補題は `lem:div-coprime-divides` および `def:prime` を待機し、`cor:pc-euclid-many` は Euclid の補題を待機します。ノード `prop:ind-prime-product` は `def:prime` を待ち、基本定理は `cor:pc-euclid-many` および `prop:ind-prime-product` を待ちます。
:::

::: solution exr:blue-draw-short
5 つのノードを持つ 1 つのブループリント: `def:divides`; `prop:divides-rules`。`def:divides` を使用します。 `def:prime`。`def:divides` を使用します。 `ex:ind-prime-divisor`、各 $N \ge 2$ には `def:prime` を使用する素数があります。 `thm:infinitely-many-primes` は、`prop:divides-rules`、`def:prime`、および `ex:ind-prime-divisor` を使用します。定理の証明には、$q \mid N$ と $q \mid M$ が $q \mid N - M$ を与えるという規則と、1 を割る素数がないという事実が必要です。どちらも規則と素数の定義から得られます。トポロジー的順序の 1 つは、上記のリストの順序です。グラフには 6 つの円弧があります。`def:divides` から `prop:divides-rules` および `def:prime` まで、`def:prime` から `ex:ind-prime-divisor` および定理まで、および `prop:divides-rules` および `ex:ind-prime-divisor` から定理までです。
:::

::: solution exr:blue-colours
この章の状態では、ノードは「使用するノードの 1 つが証明されていないため、準備ができていません」と述べられていますが、そのステートメントはLeanです。 `leanblueprint` のルールに基づいて証明を開始できます。使用する両方のノードが記述されているだけで十分です。
:::

::: solution exr:blue-history-order
Automath (1977) の *Grundlagen* のチェック。 Coq (2005) の 4 色定理。 Coq (2012) の奇数次定理。 HOL ライトとイザベル (2014) のフライスペックの終わり。 Lean 3 (2022) での Liquid Tensor 実験の終了。 Lean 4 (2023) の PFR 予想。
:::

::: solution exr:blue-write-chapter
カーネル基準は定義のみを使用し、ランクヌルリティは次元理論を使用し、系は両方を使用します。

```latex
\begin{theorem}[Rank-nullity]\label{thm:fla-rank-nullity}
  \lean{LinearMap.finrank_range_add_finrank_ker} \leanok
  \uses{def:fla-kernel, def:fla-image}
  If $V$ has finite dimension, then $\dim \operatorname{im} T + \dim \ker T = \dim V$.
\end{theorem}
\begin{proof}
  \leanok \uses{thm:fla-kernel-image-subspaces}
  Extend a basis of the kernel to a basis of $V$.
\end{proof}

\begin{theorem}\label{thm:fla-kernel-injective}
  \lean{LinearMap.ker_eq_bot} \leanok \uses{def:fla-kernel}
  $T$ is injective exactly when $\ker T = \{0\}$.
\end{theorem}
\begin{proof}
  \leanok
  If $T u = T v$, then $u - v$ is in the kernel.
\end{proof}

\begin{corollary}\label{cor:fla-injective-iff-surjective}
  \lean{LinearMap.injective_iff_surjective} \leanok
  An operator of a space of finite dimension is injective exactly when it is surjective.
\end{corollary}
\begin{proof}
  \leanok \uses{thm:fla-rank-nullity, thm:fla-kernel-injective}
  $T$ is injective iff $\dim \ker T = 0$ iff $\dim \operatorname{im} T = \dim V$.
\end{proof}
```

セクション 9.6 の順位ヌル性の証明でも補体の存在を使用します。完全なブループリントでは、これはもう 1 つのノード、または Mathlib を指す `\mathlibok` ノードになります。
:::

::: solution exr:blue-orders
ノード $a$ は $b$ および $c$ の前にあり、両方とも $d$ の前にあります。したがって、$e$ がない場合、$a, b, c, d$ と $a, c, b, d$ の 2 つの注文があります。ノード $e$ は、そのような注文の 5 つの場所のいずれかに入ることができるため、$2 \cdot 5 = 10$ の注文が存在します。そのうちの 2 つは、$e$ で始まります: $e, a, b, c, d$ と $e, a, c, b, d$。
:::

::: solution exr:blue-workers-bound
毎日、ワーカーは最大 $k$ ノードを証明するため、$t$ 日後には最大 $kt$ ノードが証明されます。すべての $n$ ノードは、$kt \ge n$、つまり $t \ge \lceil n/k \rceil$ の場合にのみ証明されます。 $v_1, \dots, v_L$ を、$v_i$ から $v_{i+1}$ までの弧を持つ最長パスのノードとする。ノード $v_{i+1}$ は、$v_i$ が証明された翌日にのみ開始できるため、$v_i$ は $i$ 日以降に証明され、$v_L$ は $L$ 日以降に証明されます。 PFR グラフの場合、境界は 2 人のワーカーの場合は $\max(17, 47) = 47$、4 人のワーカーの場合は $\max(17, 24) = 24$、8 人のワーカーの場合は $\max(17, 12) = 17$ です。プログラムには 47 日、24 日、17 日が必要なので、その計画が最適です。
:::

::: solution exr:blue-eight-days
最長経路は、`thm:well-ordering`、`thm:division-algorithm`、`thm:bezout`、`lem:div-coprime-divides`、`thm:euclid-lemma`、`cor:pc-euclid-many`、および基本定理です。 7 日間の計画では、このパスの $i$ 番目のノードが $i$ 日に正確に証明されなければなりません。したがって、`thm:bezout` は 3 日目に証明され、それが使用するすべてのノード (`prop:divides-rules`、`thm:division-algorithm`、`thm:well-ordering`、`def:gcd` では `def:divides`) も 2 日目までに証明されます。ノード `prop:divides-rules` と `def:gcd` は `def:divides` を使用するため、`def:divides` は 1 日目に証明され、両方とも 2 日目に証明されます。ノード `thm:division-algorithm` も 2 日目に証明されます。これは、2 人のワーカーに対して 2 日目に 3 つのノードということになりますが、これは不可能です。したがって、作業員 2 人では少なくとも 8 日が必要になります。
:::

::: solution exr:blue-leanblueprint-ready
13 個の証明すべてを一度に開始できます。各ノードが記述されているため、証明が使用する各ノードが記述されています。 2 人のワーカーには $\lceil 13/2 \rceil = 7$ 日が必要で、13 人のワーカーには 1 日が必要です。これは @exr:blue-workers-bound と矛盾しません。なぜなら、その境界は、使用するノードが証明された場合にのみ証明を開始できると想定しているからです。 Lean の `sorry` を使用すると、証明にまだ証明のない補題を使用できるため、チェーンが作業に順序を強制法することがなくなります。最後の証明の日は、`sorry` なしで定理全体が証明された最初の日です。
:::

::: solution exr:blue-frontier-run
`go test -v` の実行は、テスト `TestFTA`、`TestPFR`、`TestFrontierAllAtOnce`、`TestCycle`、および `TestParseErrors` に合格します。以下のテストは、各ラウンドですべての準備ができているノードを証明し、フロンティアのサイズをチェックします。

```go file=examples/F4/blueprint/blueprint_test.go region=rounds
func TestFrontierAllAtOnce(t *testing.T) {
    g := load(t, "pfr.txt")
    done := map[string]bool{}
    var sizes []int
    for len(done) < len(g.Nodes) {
        front := Ready(g, done)
        sizes = append(sizes, len(front))
        for _, v := range front {
            done[v] = true
        }
    }
    want := []int{13, 14, 9, 11, 8, 4, 5, 9, 5, 5, 3, 2, 1, 1, 1, 1, 2}
    if len(sizes) != len(want) {
        t.Fatalf("sizes %v", sizes)
    }
    for i := range want {
        if sizes[i] != want[i] {
            t.Fatalf("sizes %v, want %v", sizes, want)
        }
    }
}
```

17 ラウンドがあり、フロンティアは 13、14、9、11、8、4、5、9、5、5、3、2、1、1、1、1、2 ノードです。 $i$ ラウンドでは、$i$ の帰納法が示すように、テストは、そのノードで終わる最長パスが $i$ ノードを持つノードを証明します。したがって、ラウンド数は最長パス上のノードの数 17 になります。
:::

::: solution exr:blue-ready-lean
ソリューションのLean コードは 1 つのファイルを形成します。ノードが完了していないとき、およびノー​​ドが使用する各ノードが完了しているときは、ノードは準備完了です。最初の請求項は定義から導かれます。 2 つ目では、関係 `uses` は有限型でサイクルを持たないため、十分に根拠があり、`uses` の未完了かつ最小限のノードが準備されています。

```lean
namespace F4.Sol

def Ready {α : Type} (uses : α → α → Prop) (done : Set α) (b : α) : Prop :=
  b ∉ done ∧ ∀ a, uses a b → a ∈ done

theorem ready_independent {α : Type} (uses : α → α → Prop) (done : Set α) (a b : α)
    (ha : Ready uses done a) (hb : Ready uses done b) : ¬ uses a b :=
  fun hab => ha.1 (hb.2 a hab)

theorem exists_ready {α : Type} [Finite α] (uses : α → α → Prop)
    (acyclic : ∀ a, ¬ Relation.TransGen uses a a) (done : Set α) (h : ∃ b, b ∉ done) :
    ∃ b, Ready uses done b := by
  have : Std.Irrefl (Relation.TransGen uses) := ⟨acyclic⟩
  have wf : WellFounded uses :=
    (Finite.wellFounded_of_trans_of_irrefl (Relation.TransGen uses)).mono
      (fun _ _ hab => Relation.TransGen.single hab)
  obtain ⟨b, hb, hmin⟩ := wf.has_min doneᶜ h
  refine ⟨b, hb, fun a hab => ?_⟩
  by_contra ha
  exact hmin a ha hab
```

関係 `Relation.TransGen uses` は推移的であり、`acyclic` はそれが非反射的であると述べています。有限型では、そのような関係は `Finite.wellFounded_of_trans_of_irrefl` によって十分に確立されており、`WellFounded.mono` はこれをそれに含まれる `uses` に渡します。次に、`WellFounded.has_min` は、`b` が `done` の外側のノードを使用しないように、`done` の外側にノード `b` を与えます。これは、Mathlib がすでに行っている形式での、紙の上での証明の手順です。
:::

::: solution exr:blue-two-nodes
`IsCoprime a b` の定義は `∃ u v, u * a + v * b = 1` です。 `c` を掛けます。次に、`c = a * (u * c) + v * (b * c)`、`a` で両方の項を割ります。

```lean
theorem coprime_dvd (a b c : ℤ) (hab : IsCoprime a b) (h : a ∣ b * c) : a ∣ c := by
  obtain ⟨u, v, huv⟩ := hab
  have hc : c = a * (u * c) + v * (b * c) := by linear_combination (-c) * huv
  rw [hc]
  exact dvd_add (dvd_mul_right a _) (dvd_mul_of_dvd_right h v)

theorem euclid_lemma (p a b : ℤ) (hp : Irreducible p) (h : p ∣ a * b) :
    p ∣ a ∨ p ∣ b := by
  by_cases ha : p ∣ a
  · exact Or.inl ha
  · exact Or.inr (coprime_dvd p a b ((Irreducible.coprime_iff_not_dvd hp).2 ha) h)

end F4.Sol
```

補題 `Irreducible.coprime_iff_not_dvd` は、既約 `p` が `a` を割り切れない場合、正確に `a` と互いに素であることを示します。これら 2 つの定理はブループリントの 2 つのノードであり、@fig:blue-frontier のアークにあるように、2 番目の定理は最初のノードを使用します。
:::

::: solution exr:blue-kepler
1998 年の証明には 3 種類の計算が含まれていました。多数の線形プログラム、区間演算による多くの非線形不等式のチェック、および飼いならされた平面グラフのリストです。 Flyspeck は、HOL Light で不等式と線形計画をチェックしました。線形プログラムの場合、外部のソルバーが答えを見つけ、HOL Light がそれらの短い証明書をチェックしました。ニプコウと彼の共著者は Isabelle のグラフのリストをチェックし、このリストに関する 1 つのステートメントで 2 つの部分が一致します。グラフの作業は Isabelle で行われたため、結果は 2 つのシステムに依存します。文書 [@hales2017] の紹介文と読み比べてください。
:::

::: solution exr:blue-lte-lessons
抽象化境界は、作業を分割する Lean の定義またはステートメントです。一方では人々がそれを証明し、他方では人々がそれを利用しており、どちらの側も相手方の詳細を必要としません。仕様に基づいた開発では、チームは最初に仕様として正式なステートメントを作成し、その後で証明を作成します。第 9 章では、Mathlib の次元 `Module.finrank` は抽象化境界です。順位無効の証明には、その定義ではなく法則が使用されます。証明の前に `sorry` でチェックされるセクション 9.1 の正式なステートメントは、最初に来る仕様の小さなケースです。あなたの答えを文書 [@commelin2024] と比較してください。
:::
