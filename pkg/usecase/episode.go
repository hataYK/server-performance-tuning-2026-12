package usecase

import (
	"context"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/entity"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/errcode"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/external"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/repository"
	"github.com/aws/aws-xray-sdk-go/xray"
	"golang.org/x/sync/errgroup"
)

type ListEpisodesRequest struct {
	Limit    int
	Offset   int
	SeasonID string
	SeriesID string
}

type ListEpisodesResponse struct {
	Episodes entity.Episodes
	Series   entity.SeriesMulti
	Seasons  entity.Seasons
}

func (u *UsecaseImpl) ListEpisodes(ctx context.Context, req *ListEpisodesRequest) (*ListEpisodesResponse, error) {
	ctx, seg := xray.BeginSubsegment(ctx, "usecase.UsecaseImpl#ListEpisodes")
	defer seg.Close(nil)

	params := &repository.ListEpisodesParams{
		Limit:    req.Limit,
		Offset:   req.Offset,
		SeasonID: req.SeasonID,
	}
	episodes, err := u.db.Episode.List(ctx, params)
	if err != nil {
		return nil, errcode.New(err)
	}
	seriesIDs := episodes.SeriesIDs()
	series, err := u.db.Series.BatchGet(ctx, seriesIDs)
	if err != nil {
		return nil, errcode.New(err)
	}
	seasonIDs := episodes.SeasonIDs()
	seasons, err := u.db.Season.BatchGet(ctx, seasonIDs)
	if err != nil {
		return nil, errcode.New(err)
	}

	episodeIDs := episodes.IDs()

	var (
		ads   []external.Ad
		views []external.View
		recs  []external.Recommendation
	)
	eg, egCtx := errgroup.WithContext(ctx)
	eg.Go(func() (err error) {
		ads, err = u.external.ListAds(egCtx, episodeIDs)
		return err
	})
	eg.Go(func() (err error) {
		views, err = u.external.ListViews(egCtx, episodeIDs)
		return err
	})
	eg.Go(func() (err error) {
		recs, err = u.external.ListRecommendations(egCtx, episodeIDs)
		return err
	})
	if err := eg.Wait(); err != nil {
		return nil, errcode.New(err)
	}
	external.MergeIntoEpisodes(episodes, ads, views, recs)

	go func() {
		_ = u.external.SendViewEvents(context.WithoutCancel(ctx), episodeIDs)
	}()

	resp := &ListEpisodesResponse{
		Episodes: episodes,
		Series:   series,
		Seasons:  seasons,
	}
	sanitizeListEpisodes(resp)
	return resp, nil
}
